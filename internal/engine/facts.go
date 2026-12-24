package engine

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type fact struct {
	text                 string
	wholeStart, wholeEnd bool
}

func extract(pattern *regexp.Regexp, original string) []fact {
	group := pattern.NumSubexp()
	var found []fact
	at := map[string]int{}
	for line := range strings.SplitSeq(original, "\n") {
		for _, m := range pattern.FindAllStringSubmatchIndex(line, -1) {
			from, to := m[2*group], m[2*group+1]
			if from < 0 || from == to {
				continue
			}
			f := fact{line[from:to], !joined(line, from), !joined(line, to)}
			i, known := at[f.text]
			if !known {
				at[f.text] = len(found)
				found = append(found, f)
				continue
			}
			found[i].wholeStart = found[i].wholeStart && f.wholeStart
			found[i].wholeEnd = found[i].wholeEnd && f.wholeEnd
		}
	}
	return found
}

func (f fact) visible(text string) bool {
	for from := 0; ; {
		at := strings.Index(text[from:], f.text)
		if at < 0 {
			return false
		}
		start := from + at
		if !(f.wholeStart && joined(text, start)) && !(f.wholeEnd && joined(text, start+len(f.text))) {
			return true
		}
		_, size := utf8.DecodeRuneInString(text[start:])
		from = start + size
	}
}

func joined(text string, at int) bool {
	before, _ := utf8.DecodeLastRuneInString(text[:at])
	after, _ := utf8.DecodeRuneInString(text[at:])
	return at > 0 && at < len(text) && word(before) && word(after)
}

func word(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
