// Package wording measures how a request is written and compares a set of our requests with those of real people.
package wording

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Text is one request, taken apart into what a person typed and what was pasted.
type Text struct {
	Raw string
	// Typed holds the lines a person wrote, without blocks of code, logs and addresses.
	Typed string
	// Words are the words of Typed, and Pasted counts the words of everything else.
	Words  []string
	Pasted int
}

var (
	fenced  = regexp.MustCompile("(?s)```.*?(?:```|$)")
	address = regexp.MustCompile(`https?://\S+`)
	mention = regexp.MustCompile(`^\s*@copilot\b[,:]?`)
	word    = regexp.MustCompile(`[\pL\pN][\pL\pN'’_./#+@-]*`)
	pasted  = []*regexp.Regexp{
		regexp.MustCompile(`^\s*(?:at [\w.$<>]+[(:/]|\d+>|File "|Traceback|Caused by|\d{4}-\d\d-\d\d[T ]\d\d:|\[\d\d:|\$ |>>> |\+\+\+ |--- |@@ |\| |\w:\\)`),
		regexp.MustCompile(`^\s*\[?(?:ERROR|WARN|WARNING|INFO|DEBUG|FATAL|TRACE)\b[\]:]`),
		regexp.MustCompile(`^\s*[\w./\\-]+:\d+(?::\d+)?:?\s`),
		regexp.MustCompile(`[;{}]\s*$`),
		regexp.MustCompile(`^\s*(?:</?\w[^>]*>|//|/\*|\*/|#include|import |from \w+ import|def \w+\(|func \w|class \w+[:({]|return\b.*[;)]$|[\w.]+ = .*[()\[\]"'])`),
	}
)

const longest = 20_000

// Read takes one request apart; it looks at the first 20,000 bytes only.
func Read(raw string) Text {
	raw = strings.ToValidUTF8(raw[:min(len(raw), longest)], "")
	t := Text{Raw: strings.TrimSpace(strings.ReplaceAll(raw, "\r", ""))}
	text := mention.ReplaceAllString(t.Raw, "")
	rest := fenced.ReplaceAllString(text, "\n")
	kept := []string{}
	for line := range strings.Lines(rest) {
		line = strings.TrimRight(line, "\n")
		if slices.ContainsFunc(pasted, func(p *regexp.Regexp) bool { return p.MatchString(line) }) {
			continue
		}
		kept = append(kept, line)
	}
	t.Typed = strings.TrimSpace(strings.Join(kept, "\n"))
	t.Words = word.FindAllString(address.ReplaceAllString(t.Typed, " "), -1)
	t.Pasted = max(0, len(strings.Fields(text))-len(strings.Fields(t.Typed)))
	return t
}

var foreign = regexp.MustCompile(`(?i)(?:^|\s)(?:que|para|una|les|des|est|und|der|die|nicht|não|uma|como|het|een|voor|il|della|per|och|nie|jest|dla|los|del|con|por|em|ao|mit|ich|pour|dans|sur|avec|je|et|ce|tu|un|di|untuk|yang|dan|na|se|si|av|och|som|zu|auf|ein|eine|la|le|el|is het|op)(?:\s|$)`)

// English guesses whether a request is written in English; a short one without a sign of another language counts as English.
func (t Text) English() bool {
	letters, other := 0, 0
	for _, r := range t.Typed {
		if unicode.IsLetter(r) {
			letters++
			if r > unicode.MaxASCII {
				other++
			}
		}
	}
	hits := len(foreign.FindAllString(t.Typed, -1))
	return letters > 0 && other*50 <= letters && hits*12 <= len(t.Words)
}
