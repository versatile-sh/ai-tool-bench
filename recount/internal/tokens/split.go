package tokens

import (
	"strings"
	"unicode"
)

var contractions = []string{"re", "ve", "ll", "s", "t", "m", "d"}

func isNumber(r rune) bool    { return unicode.In(r, unicode.N) }
func isLineBreak(r rune) bool { return r == '\r' || r == '\n' }

func isUpperish(r rune) bool {
	return unicode.In(r, unicode.Lu, unicode.Lt, unicode.Lm, unicode.Lo, unicode.M)
}

func isLowerish(r rune) bool {
	return unicode.In(r, unicode.Ll, unicode.Lm, unicode.Lo, unicode.M)
}

func isSymbol(r rune) bool {
	return !unicode.IsSpace(r) && !unicode.IsLetter(r) && !isNumber(r)
}

func isPrefix(r rune) bool {
	return !isLineBreak(r) && !unicode.IsLetter(r) && !isNumber(r)
}

func run(text []rune, from int, class func(rune) bool) int {
	for from < len(text) && class(text[from]) {
		from++
	}
	return from
}

func contraction(text []rune, at int) int {
	if at >= len(text) || text[at] != '\'' {
		return at
	}
	for _, suffix := range contractions {
		end := at + 1 + len(suffix)
		if end <= len(text) && strings.EqualFold(string(text[at+1:end]), suffix) {
			return end
		}
	}
	return at
}

func numberOrSymbols(text []rune, at int, tail func(rune) bool) int {
	if isNumber(text[at]) {
		return min(run(text, at, isNumber), at+3)
	}
	start := at
	if text[at] == ' ' {
		start++
	}
	if end := run(text, start, isSymbol); end > start {
		return run(text, end, tail)
	}
	return at
}

func spaces(text []rune, at int) int {
	end := run(text, at, unicode.IsSpace)
	for i := end; i > at; i-- {
		if isLineBreak(text[i-1]) {
			return i
		}
	}
	if end < len(text) && end-at > 1 {
		return end - 1
	}
	return end
}

func nextCL100K(text []rune, at int) int {
	if end := contraction(text, at); end > at {
		return end
	}
	start := at
	if isPrefix(text[at]) {
		start++
	}
	if end := run(text, start, unicode.IsLetter); end > start {
		return end
	}
	if end := numberOrSymbols(text, at, isLineBreak); end > at {
		return end
	}
	if run(text, at, unicode.IsSpace) == len(text) {
		return len(text)
	}
	return spaces(text, at)
}

func capitalisedWord(text []rune, at int) int {
	upper := run(text, at, isUpperish)
	if end := run(text, upper, isLowerish); end > upper {
		return end
	}
	for i := upper; i > at; i-- {
		if isLowerish(text[i-1]) {
			return i
		}
	}
	return at
}

func nextO200K(text []rune, at int) int {
	starts := []int{at}
	if isPrefix(text[at]) {
		starts = []int{at + 1, at}
	}
	for _, start := range starts {
		if end := capitalisedWord(text, start); end > start {
			return contraction(text, end)
		}
	}
	for _, start := range starts {
		if end := run(text, start, isUpperish); end > start {
			return contraction(text, run(text, end, isLowerish))
		}
	}
	tail := func(r rune) bool { return isLineBreak(r) || r == '/' }
	if end := numberOrSymbols(text, at, tail); end > at {
		return end
	}
	return spaces(text, at)
}

func split(text string, next func([]rune, int) int) []string {
	runes := []rune(text)
	var pieces []string
	for at := 0; at < len(runes); {
		end := next(runes, at)
		pieces = append(pieces, string(runes[at:end]))
		at = end
	}
	return pieces
}
