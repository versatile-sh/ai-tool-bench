// Package prose reads a text so that a fact can be found in it in any wording: "2:30 pm" is "half past two",
// "€18.4k" is "18,400 euros", and a cell of a table stands beside the head of its column.
package prose

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Word is one word of a text, or one number, also when it was spelled with several words.
type Word struct {
	// Lower is the word as somebody wrote it, in lower case.
	Lower string
	// Forms are its readings, the usual one first: "2:30" can be at night or in the afternoon.
	Forms []string
	// Value is set for every number.
	Value *float64
	// Name means a capital letter in the middle of a sentence.
	Name bool
	// Quiet words are code, addresses, and the head of a table that is repeated for each row.
	Quiet bool
}

type segment struct {
	text  string
	quiet bool
	title bool
}

var (
	fence    = regexp.MustCompile("^\\s*(?:```|~~~)")
	heading  = regexp.MustCompile(`^\s{0,3}#{1,6}\s+`)
	item     = regexp.MustCompile(`^\s*(?:[-*+•]|\d{1,2}[.)])\s+`)
	ruler    = regexp.MustCompile(`^\s*(?:[-*_=]\s*){3,}$`)
	columns  = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(?:\|\s*:?-+:?\s*)+\|?\s*$`)
	boldLine = regexp.MustCompile(`^\s*(?:\*\*|__)[^*_]+(?:\*\*|__):?\s*$`)
	boldHead = regexp.MustCompile(`^\s*(?:\*\*|__)[^*_]+(?::(?:\*\*|__)|(?:\*\*|__):)`)
	quoted   = regexp.MustCompile(`^\s*>\s?`)
	inline   = regexp.MustCompile("`([^`]+)`|!?\\[([^\\]]*)\\]\\(([^)]*)\\)|(https?://[^\\s)>]+)|<[^>\\n]+>")
	label    = regexp.MustCompile(`^[^:.!?]{1,60}:(?:[\s*]|$)`)
)

// Read turns Markdown into words that can be compared with another wording of the same text.
func Read(markdown string) []Word {
	out := []Word{}
	for _, s := range segments(markdown) {
		at, from := len(out), 0
		for _, m := range inline.FindAllStringSubmatchIndex(s.text, -1) {
			out = append(out, scan(s.text[from:m[0]], s.quiet)...)
			from = m[1]
			for i, code := range []bool{true, false, true, true} {
				if first, last := m[2*i+2], m[2*i+3]; first >= 0 {
					out = append(out, scan(s.text[first:last], s.quiet || code)...)
				}
			}
		}
		out = append(out, scan(s.text[from:], s.quiet)...)
		if s.title {
			for i := range out[at:] {
				out[at+i].Name = false
			}
		}
	}
	return slices.DeleteFunc(measures(clocks(numerals(out))), func(w Word) bool {
		return slices.Contains([]string{"the", "a", "an", "of", "even"}, w.Lower)
	})
}

func segments(markdown string) []segment {
	out, open := []segment{}, []string{}
	flush := func() {
		if len(open) > 0 {
			text := strings.Join(open, " ")
			out, open = append(out, segment{text: text, title: boldLine.MatchString(text)}), nil
		}
	}
	lines, fenced := strings.Split(strings.ReplaceAll(markdown, "\r", ""), "\n"), false
	for i := 0; i < len(lines); i++ {
		line := quoted.ReplaceAllString(lines[i], "")
		switch {
		case fence.MatchString(line):
			flush()
			fenced = !fenced
		case fenced:
			out = append(out, segment{text: line, quiet: true})
		case strings.TrimSpace(line) == "" || ruler.MatchString(line):
			flush()
		case strings.Contains(line, "|") && i+1 < len(lines) && columns.MatchString(lines[i+1]):
			flush()
			rows := []string{line}
			for i += 2; i < len(lines) && strings.Contains(lines[i], "|"); i++ {
				rows = append(rows, lines[i])
			}
			i--
			out = append(out, table(rows)...)
		case heading.MatchString(line):
			flush()
			out = append(out, segment{text: heading.ReplaceAllString(line, ""), title: true})
		case item.MatchString(line):
			flush()
			open = append(open, item.ReplaceAllString(line, ""))
		case boldHead.MatchString(line):
			flush()
			open = append(open, line)
		default:
			open = append(open, line)
		}
	}
	flush()
	return out
}

func table(rows []string) []segment {
	out, head := []segment{}, cells(rows[0])
	for _, name := range head {
		out = append(out, segment{text: name, title: true})
	}
	for _, row := range rows[1:] {
		for i, cell := range cells(row) {
			if i < len(head) {
				out = append(out, segment{text: head[i], quiet: true})
			}
			out = append(out, segment{text: cell})
		}
	}
	return out
}

func cells(row string) []string {
	return strings.Split(strings.Trim(strings.TrimSpace(row), "|"), "|")
}

const amount = `(\d{1,3}(?:,\d{3})+(?:\.\d+)?|\d+(?:\.\d+)?)(\s?(?:thousand|million|billion|bn|m|k)\b)?`

var plain = []struct {
	old *regexp.Regexp
	new string
}{
	{regexp.MustCompile(`[‘’ʼ]`), "'"},
	{regexp.MustCompile(`[“”„«»]`), `"`},
	{regexp.MustCompile(`(?i)\bcan(?:'t|not)\b`), "can not"},
	{regexp.MustCompile(`(?i)\bwon't\b`), "will not"},
	{regexp.MustCompile(`(?i)n't\b`), " not"},
	{regexp.MustCompile(`(?i)'m\b`), " am"},
	{regexp.MustCompile(`(?i)'re\b`), " are"},
	{regexp.MustCompile(`(?i)'ve\b`), " have"},
	{regexp.MustCompile(`(?i)'ll\b`), " will"},
	{regexp.MustCompile(`(\d)[\x{00A0}\x{2009}\x{202F}](\d{3})\b`), "$1$2"},
	{regexp.MustCompile(`[\x{00A0}\x{2009}\x{202F}]`), " "},
	{regexp.MustCompile(`\b(\d{1,3}) (\d{3}\s?(?:€|euros?\b|EUR\b))`), "$1$2"},
	{regexp.MustCompile(`(\d)\s?½`), "$1.5"},
	{regexp.MustCompile(`½|\b1/2\b`), "half"},
	{regexp.MustCompile(`⅓|\b1/3\b`), " one third"},
	{regexp.MustCompile(`⅔|\b2/3\b`), " two thirds"},
	{regexp.MustCompile(`¼|\b1/4\b`), " one quarter"},
	{regexp.MustCompile(`¾|\b3/4\b`), " three quarters"},
	{regexp.MustCompile(`(^|[\s(])[-\x{2212}](\d)`), "${1}minus $2"},
	{regexp.MustCompile(`[\x{2010}-\x{2015}\x{2212}]`), " - "},
	{regexp.MustCompile(`≥|>=`), " at least "},
	{regexp.MustCompile(`≤|<=`), " at most "},
	{regexp.MustCompile(`[~≈]\s?(\d)`), " about $1"},
	{regexp.MustCompile(`(\d)\+`), "$1 or more"},
	{regexp.MustCompile(`&`), " and "},
	{regexp.MustCompile(`×`), " x "},
	{regexp.MustCompile(`[°º](?:\s?[Cc]\b)?|(\d)\s?C\b`), "$1 degrees "},
	{regexp.MustCompile(`(?i)%|\bper cent\b|\bpct\b`), " percent "},
	{regexp.MustCompile(`(?i)(?:€|\bEUR\s)\s?` + amount), "$1$2 euros"},
	{regexp.MustCompile(`(?i)\$\s?` + amount), "$1$2 dollars"},
	{regexp.MustCompile(`(?i)£\s?` + amount), "$1$2 pounds"},
	{regexp.MustCompile(`€|\bEUR\b`), " euros "},
	{regexp.MustCompile(`(?i)\b(km|m|l|g|kg|mg|ml|kilomet(?:re|er)s?|met(?:re|er)s?|lit(?:re|er)s?)\s?/\s?(h|hour|min|minute|s|second|day)\b`), "$1 per $2"},
}

var pieces = regexp.MustCompile(`(?i)(?P<iso>\d{4}-\d{2}-\d{2})\b` +
	`|(?P<half>\d{1,2}(?:[:.]\d{2})?)\s?(?P<ampm>[ap])\.?m\b\.?` +
	`|(?P<time>\d{1,2}:\d{2})\b` +
	`|(?P<version>v\d+(?:\.\d+)*|\d+(?:\.\d+){2,})\b` +
	`|(?P<ordinal>\d+)(?:st|nd|rd|th)\b` +
	`|(?P<number>\d{1,3}(?:,\d{3})+(?:\.\d+)?|\d+(?:\.\d+)?)` +
	`|(?P<word>\p{L}+(?:\d[\p{L}\d]*|(?:'\p{L}+)*))`)

func scan(text string, quiet bool) []Word {
	for _, p := range plain {
		text = p.old.ReplaceAllString(text, p.new)
	}
	out, lead := []Word{}, len(label.FindString(text))
	for _, m := range pieces.FindAllStringSubmatchIndex(text, -1) {
		part := map[string]string{}
		for i, name := range pieces.SubexpNames() {
			if m[2*i] >= 0 {
				part[name] = strings.ToLower(text[m[2*i]:m[2*i+1]])
			}
		}
		for _, w := range words(part) {
			w.Quiet = quiet
			w.Name = part["word"] != "" && m[0] >= lead && unicode.IsUpper([]rune(text[m[0]:])[0]) && running(text[:m[0]])
			out = append(out, w)
		}
	}
	return out
}

func running(before string) bool {
	runes := []rune(strings.TrimRight(before, " *_"))
	if len(runes) == 0 {
		return false
	}
	last := runes[len(runes)-1]
	return unicode.IsLetter(last) || unicode.IsDigit(last) || strings.ContainsRune(",)'", last)
}

func words(part map[string]string) []Word {
	whole := part[""]
	switch {
	case part["iso"] != "":
		month, _ := strconv.Atoi(whole[5:7])
		name := months[min(max(month, 1), 12)-1]
		return []Word{figure(whole[8:]), {Lower: name, Forms: []string{stem(name)}}, figure(whole[:4])}
	case part["half"] != "":
		return []Word{{Lower: whole, Forms: []string{moment(part["half"], part["ampm"])}}}
	case part["time"] != "":
		return []Word{{Lower: whole, Forms: moments(whole)}}
	case part["version"] != "":
		return []Word{{Lower: whole, Forms: []string{strings.TrimPrefix(whole, "v")}}}
	case part["ordinal"] != "":
		return []Word{ordinal(part["ordinal"])}
	case part["number"] != "":
		return []Word{figure(whole)}
	default:
		return []Word{{Lower: whole, Forms: readings(whole)}}
	}
}

func stem(s string) string {
	s = strings.Replace(strings.TrimSuffix(s, "'s"), "our", "or", 1)
	if len(s) > 3 && strings.HasSuffix(s, "s") && !strings.HasSuffix(s, "ss") && !strings.HasSuffix(s, "us") && !strings.HasSuffix(s, "is") {
		s = s[:len(s)-1]
	}
	if len(s) > 3 && strings.HasSuffix(s, "e") {
		s = s[:len(s)-1]
	}
	if len(s) > 3 && strings.HasSuffix(s, "y") {
		s = s[:len(s)-1] + "i"
	}
	if len(s) > 4 && strings.HasSuffix(s, "ter") {
		s = s[:len(s)-2] + "r"
	}
	return s
}
