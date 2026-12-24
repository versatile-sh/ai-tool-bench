// Package usage counts which shell commands coding agents ran in recorded sessions, and how those commands ended.
package usage

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	assignment = regexp.MustCompile(`^[\p{L}\p{N}_]+=`)
	shortFlag  = regexp.MustCompile(`\s-n([^\p{L}\p{N}_]|$)`)
	wrapper    = regexp.MustCompile(`^(/bin/|/usr/bin/)?(ba|z)?sh -l?c `)
	prefixes   = []string{"sudo", "time", "(", "{", "then", "do", "else", "!"}
)

func space(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

func wordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

type splitter struct {
	pipelines [][]string
	pipeline  []string
	word      strings.Builder
	quote     byte
}

// Pipelines splits a shell line into its pipelines, and each pipeline into its commands.
func Pipelines(command string) [][]string {
	s := &splitter{}
	for i := 0; i < len(command); i++ {
		i += s.read(command[i:])
	}
	s.end()
	return s.pipelines
}

func (s *splitter) read(rest string) (extra int) {
	switch c := rest[0]; {
	case s.quote != 0:
		return s.quoted(rest)
	case c == '\\' && len(rest) > 1:
		s.word.WriteString(rest[:2])
		return 1
	case c == '\'' || c == '"':
		s.quote = c
		s.word.WriteByte(c)
	case strings.HasPrefix(rest, "&&") || strings.HasPrefix(rest, "||"):
		s.end()
		return 1
	case c == ';' || c == '\n':
		s.end()
	case c == '|':
		s.cut()
	default:
		s.word.WriteByte(c)
	}
	return 0
}

func (s *splitter) quoted(rest string) (extra int) {
	c := rest[0]
	s.word.WriteByte(c)
	if c == '\\' && s.quote == '"' && len(rest) > 1 {
		s.word.WriteByte(rest[1])
		return 1
	}
	if c == s.quote {
		s.quote = 0
	}
	return 0
}

func (s *splitter) cut() {
	s.pipeline = append(s.pipeline, strings.TrimFunc(s.word.String(), space))
	s.word.Reset()
}

func (s *splitter) end() {
	s.cut()
	if slices.ContainsFunc(s.pipeline, func(c string) bool { return c != "" }) {
		s.pipelines = append(s.pipelines, s.pipeline)
	}
	s.pipeline = nil
}

// Name says what kind of command one part of a pipeline is, such as "git diff" or "sed -n"; false when it runs nothing.
func Name(command string) (string, bool) {
	words := strings.FieldsFunc(command, space)
	for len(words) > 0 && (assignment.MatchString(words[0]) || slices.Contains(prefixes, words[0])) {
		words = words[1:]
	}
	if len(words) > 0 && words[0] == "timeout" {
		words = words[min(2, len(words)):]
	}
	if len(words) == 0 || strings.HasPrefix(words[0], "#") {
		return "", false
	}
	head := strings.TrimLeft(words[0], "(")
	head = head[strings.LastIndexByte(head, '/')+1:]
	switch {
	case head == "git":
		return gitName(words[1:]), true
	case head == "sed" && shortFlag.MatchString(" "+strings.Join(words[1:], " ")):
		return "sed -n", true
	case head == "sed":
		return "sed other", true
	case head == "cat" && len(words) > 1 && (strings.HasPrefix(words[1], ">") || strings.HasPrefix(words[1], "<<")):
		return "cat into a file", true
	}
	return head, true
}

func gitName(rest []string) string {
	for len(rest) > 0 && strings.HasPrefix(rest[0], "-") {
		if rest[0] == "-C" || rest[0] == "-c" {
			rest = rest[min(2, len(rest)):]
			continue
		}
		rest = rest[1:]
	}
	if len(rest) == 0 {
		return "git"
	}
	return "git " + rest[0]
}

// Line returns the shell line that the input of a tool call asks to run, without a shell that wraps it.
func Line(input map[string]any) (string, bool) {
	given := input["command"]
	if empty(given) {
		given = input["cmd"]
	}
	line, ok := given.(string)
	if list, is := given.([]any); is {
		line, ok = joined(list)
	}
	if !ok {
		return "", false
	}
	if wrapper.MatchString(line) {
		if words, fine := shellWords(line); fine && len(words) > 2 {
			line = words[2]
		}
	}
	return line, true
}

func empty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case []any:
		return len(x) == 0
	}
	return false
}

func joined(list []any) (string, bool) {
	if len(list) > 2 && (list[1] == "-c" || list[1] == "-lc") {
		last, ok := list[len(list)-1].(string)
		return last, ok
	}
	words := make([]string, len(list))
	for i, v := range list {
		word, ok := v.(string)
		if !ok {
			return "", false
		}
		words[i] = word
	}
	return strings.Join(words, " "), true
}

type lexer struct {
	words []string
	word  strings.Builder
	open  bool
	quote byte
}

func shellWords(line string) ([]string, bool) {
	l := &lexer{}
	for i := 0; i < len(line); i++ {
		c := line[i]
		escapes := c == '\\' && l.quote != '\''
		switch {
		case escapes && i+1 == len(line):
			return nil, false
		case escapes && (l.quote == 0 || line[i+1] == '"' || line[i+1] == '\\'):
			i++
			l.add(line[i])
		default:
			l.read(c)
		}
	}
	l.end()
	return l.words, l.quote == 0
}

func (l *lexer) read(c byte) {
	switch {
	case l.quote != 0 && c == l.quote:
		l.quote = 0
	case l.quote != 0:
		l.add(c)
	case c == '\'' || c == '"':
		l.quote, l.open = c, true
	case strings.IndexByte(" \t\r\n", c) >= 0:
		l.end()
	default:
		l.add(c)
	}
}

func (l *lexer) add(c byte) {
	l.open = true
	l.word.WriteByte(c)
}

func (l *lexer) end() {
	if l.open {
		l.words = append(l.words, l.word.String())
	}
	l.word.Reset()
	l.open = false
}

// WithoutHereDocuments keeps of each here-document only what follows its marker on the first line, and drops its body.
func WithoutHereDocuments(command string) string {
	var out strings.Builder
	done := 0
	for from := 0; ; {
		at := strings.Index(command[from:], "<<")
		if at < 0 {
			break
		}
		at += from
		kept, end, ok := hereDocument(command, at+2)
		if !ok {
			from = at + 1
			continue
		}
		out.WriteString(command[done:at])
		out.WriteString(kept)
		done, from = end, end
	}
	out.WriteString(command[done:])
	return out.String()
}

func hereDocument(s string, p int) (kept string, end int, ok bool) {
	if p < len(s) && s[p] == '-' {
		p++
	}
	p = skipSpace(s, p)
	quote := ""
	if p < len(s) && (s[p] == '\'' || s[p] == '"') {
		quote = s[p : p+1]
		p++
	}
	length := tagLength(s[p:])
	for n := length; n > 0; n-- {
		after := p + n
		if !utf8.ValidString(s[p:after]) || (quote != "" && n != length) || !strings.HasPrefix(s[after:], quote) {
			continue
		}
		if kept, end, ok = body(s, after+len(quote), s[p:after]); ok {
			return kept, end, true
		}
	}
	return "", 0, false
}

func tagLength(s string) int {
	if s == "" || (s[0] != '_' && (s[0]|0x20 < 'a' || s[0]|0x20 > 'z')) {
		return 0
	}
	if at := strings.IndexFunc(s, func(r rune) bool { return !wordRune(r) }); at >= 0 {
		return at
	}
	return len(s)
}

func skipSpace(s string, p int) int {
	return len(s) - len(strings.TrimLeftFunc(s[p:], space))
}

func body(s string, from int, tag string) (kept string, end int, ok bool) {
	first := strings.IndexByte(s[from:], '\n')
	if first < 0 {
		return "", 0, false
	}
	first += from
	for at := first + 1; ; at++ {
		next := strings.IndexByte(s[at:], '\n')
		if next < 0 {
			return "", 0, false
		}
		at += next
		start := skipSpace(s, at+1)
		if !strings.HasPrefix(s[start:], tag) {
			continue
		}
		end = start + len(tag)
		if r, _ := utf8.DecodeRuneInString(s[end:]); end == len(s) || !wordRune(r) {
			return s[from:first], end, true
		}
	}
}
