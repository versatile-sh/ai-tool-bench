// Package facts extracts facts from an original text and looks for them in a shorter one.
package facts

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Fact is a value of the original; a free side may touch a letter, a digit or "_" in the other text.
type Fact struct {
	Value               string
	FreeLeft, FreeRight bool
}

// Wanted returns each different value of the first group, over all matches in every line.
func Wanted(pattern, text string) ([]Fact, error) {
	expression, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("facts pattern: %w", err)
	}
	if expression.NumSubexp() < 1 {
		return nil, fmt.Errorf("facts pattern %q has no group", pattern)
	}
	known := map[string]int{}
	var wanted []Fact
	for line := range strings.SplitSeq(text, "\n") {
		for _, match := range expression.FindAllStringSubmatchIndex(line, -1) {
			start, end := match[2], match[3]
			if start < 0 || start == end {
				continue
			}
			value := line[start:end]
			index, ok := known[value]
			if !ok {
				index = len(wanted)
				known[value] = index
				wanted = append(wanted, Fact{Value: value})
			}
			before, after := neighbours(line, start, end)
			first, _ := utf8.DecodeRuneInString(value)
			last, _ := utf8.DecodeLastRuneInString(value)
			before, after = before || !isWord(first), after || !isWord(last)
			wanted[index].FreeLeft = wanted[index].FreeLeft || before
			wanted[index].FreeRight = wanted[index].FreeRight || after
		}
	}
	return wanted, nil
}

func neighbours(text string, start, end int) (bool, bool) {
	before, _ := utf8.DecodeLastRuneInString(text[:start])
	after, _ := utf8.DecodeRuneInString(text[end:])
	return isWord(before), isWord(after)
}

func appearances(value, text string, visit func(left, right bool) bool) {
	for from := 0; ; {
		at := strings.Index(text[from:], value)
		if at < 0 {
			return
		}
		start := from + at
		if !visit(neighbours(text, start, start+len(value))) {
			return
		}
		_, size := utf8.DecodeRuneInString(value)
		from = start + size
	}
}

func isWord(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// Visible says for each fact whether the text shows it with nothing glued to a side that is not free.
func Visible(wanted []Fact, text string) []bool {
	visible := make([]bool, len(wanted))
	for i, fact := range wanted {
		appearances(fact.Value, text, func(left, right bool) bool {
			visible[i] = (fact.FreeLeft || !left) && (fact.FreeRight || !right)
			return !visible[i]
		})
	}
	return visible
}

// Count returns how many facts are visible.
func Count(visible []bool) int {
	total := 0
	for _, shown := range visible {
		if shown {
			total++
		}
	}
	return total
}
