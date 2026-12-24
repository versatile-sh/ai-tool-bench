package manifest

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

var part = regexp.MustCompile(`\{([a-z]\w*)\}`)

func readAnswers(value any) ([]result.Answer, error) {
	var tables []map[string]any
	switch list := value.(type) {
	case []map[string]any:
		tables = list
	case []any:
		for _, one := range list {
			table, ok := one.(map[string]any)
			if !ok {
				return nil, errors.New("must be a list of tables")
			}
			tables = append(tables, table)
		}
	default:
		return nil, errors.New("must be a list of tables")
	}
	if len(tables) == 0 {
		return nil, errors.New("is empty")
	}
	known := make([]result.Answer, len(tables))
	for i, table := range tables {
		for _, name := range slices.Sorted(maps.Keys(table)) {
			values, err := texts(table[name])
			if err != nil {
				return nil, fmt.Errorf("has a part %s that %w", name, err)
			}
			known[i].Set(name, values)
		}
	}
	return known, nil
}

func texts(value any) ([]string, error) {
	list, several := value.([]any)
	if !several {
		list = []any{value}
	}
	out := make([]string, len(list))
	for i, one := range list {
		text, ok := one.(string)
		if !ok || strings.TrimSpace(text) == "" {
			return nil, errors.New("must be a text or a list of texts")
		}
		out[i] = text
	}
	if len(out) == 0 {
		return nil, errors.New("must be a text or a list of texts")
	}
	return out, nil
}

// Recogniser fills the marks of a pattern with the parts of an answer.
// It returns nil when the answer lacks one of the parts, so the pattern says nothing about it.
func Recogniser(pattern string, answer result.Answer) (*regexp.Regexp, error) {
	complete := true
	filled := part.ReplaceAllStringFunc(pattern, func(mark string) string {
		values, known := answer.Get(mark[1 : len(mark)-1])
		complete = complete && known
		quoted := make([]string, len(values))
		for i, value := range values {
			quoted[i] = regexp.QuoteMeta(value)
		}
		return "(?:" + strings.Join(quoted, "|") + ")"
	})
	if !complete {
		return nil, nil //nolint:nilnil // nil says that the pattern does not apply to this answer
	}
	return regexp.Compile("(?m)" + filled)
}

// Namers compiles the patterns that find what a text names, and gives the parts that every match has, in order.
func Namers(check result.AnswerCheck) (patterns []*regexp.Regexp, parts []string, err error) {
	for i, text := range check.Named {
		pattern, err := regexp.Compile("(?m)" + text)
		if err != nil {
			return nil, nil, err
		}
		own := slices.DeleteFunc(slices.Sorted(slices.Values(pattern.SubexpNames())), func(name string) bool { return name == "" })
		if len(own) == 0 || i > 0 && !slices.Equal(own, parts) {
			return nil, nil, errors.New("every pattern of named has one named group for each part, and all of them have the same parts")
		}
		patterns, parts = append(patterns, pattern), own
	}
	return patterns, parts, nil
}

func (c Case) checkNamed() error {
	var found [][]string
	complete := func(answer result.Answer, parts []string) bool {
		return !slices.ContainsFunc(parts, func(part string) bool { return !slices.Contains(answer.Keys(), part) })
	}
	for _, check := range c.Answers {
		_, parts, err := Namers(check)
		if err != nil {
			return fmt.Errorf("answer check %q: %w", check.Name, err)
		}
		if (len(parts) == 0) != (strings.TrimSpace(check.Wrong) == "") {
			return fmt.Errorf("answer check %q: named and wrong go together", check.Name)
		}
		if len(parts) == 0 {
			continue
		}
		found = append(found, parts)
		if !slices.ContainsFunc(c.Items, func(item Item) bool {
			return slices.ContainsFunc(item.Answers, func(answer result.Answer) bool { return complete(answer, parts) })
		}) {
			return fmt.Errorf("answer check %q: no answer has the parts %s that named finds", check.Name, strings.Join(parts, ", "))
		}
	}
	for _, item := range c.Items {
		for _, neutral := range item.Neutral {
			if item.Answers == nil || !slices.ContainsFunc(found, func(parts []string) bool { return complete(neutral, parts) }) {
				return fmt.Errorf("%s: neutral needs answers and the parts that named of a check finds", item.ID)
			}
		}
	}
	return nil
}

func (c Case) checkAnswers() error {
	names := map[string]bool{}
	for _, check := range c.Answers {
		switch {
		case strings.TrimSpace(check.Name) == "" || names[check.Name] || len(check.Patterns) == 0,
			slices.ContainsFunc(c.Metrics, func(m result.Metric) bool { return m.Name == check.Name }),
			slices.ContainsFunc(c.Promises, func(p Promise) bool { return p.Name == check.Name }):
			return fmt.Errorf("answer check %q: it needs a name of its own and patterns", check.Name)
		case slices.ContainsFunc(check.Patterns, func(pattern string) bool { return !part.MatchString(pattern) }):
			return fmt.Errorf("answer check %q: a pattern without a mark such as {file} finds the same in every item", check.Name)
		}
		names[check.Name] = true
	}
	answered, seen := false, map[string]bool{}
	for _, item := range c.Items {
		if item.Answers == nil {
			continue
		}
		answered = true
		if item.Facts != nil {
			return fmt.Errorf("%s: give either facts or answers", item.ID)
		}
		for _, answer := range item.Answers {
			checks, err := c.checksOf(answer)
			if err != nil {
				return fmt.Errorf("%s: %w", item.ID, err)
			}
			if len(checks) == 0 {
				return fmt.Errorf("%s: no answer check has a pattern for the parts %s", item.ID, strings.Join(answer.Keys(), ", "))
			}
			for _, name := range checks {
				seen[name] = true
			}
		}
	}
	if answered != (len(c.Answers) > 0) || len(seen) != len(c.Answers) {
		return errors.New("answers and answer_checks go together: every check needs an answer, and every answer a check")
	}
	return c.checkNamed()
}

func (c Case) checksOf(answer result.Answer) ([]string, error) {
	var names []string
	for _, check := range c.Answers {
		applies := false
		for _, pattern := range check.Patterns {
			found, err := Recogniser(pattern, answer)
			if err != nil {
				return nil, fmt.Errorf("answer check %q: %w", check.Name, err)
			}
			applies = applies || found != nil
		}
		if applies {
			names = append(names, check.Name)
		}
	}
	return names, nil
}
