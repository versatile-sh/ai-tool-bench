package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type token struct {
	text string
	at   int
}

func (t token) end() int { return t.at + len(t.text) }

type scanner struct {
	text        string
	at          int
	script      bool
	code, notes []token
}

func scan(name, text string) (code, notes []token) {
	s := scanner{text: text, script: !strings.HasSuffix(name, ".go")}
	isCode := slices.Contains([]string{".go", ".js", ".mjs", ".cjs", ".ts", ".mts"}, filepath.Ext(name))
	for s.at < len(text) {
		if isCode {
			s.next()
		} else {
			s.inside(false)
		}
	}
	return s.code, s.notes
}

var imports = regexp.MustCompile(`(?ms)\Aimport (?:\(.*?^\)|[^\n(]*)`)

func (s *scanner) next() {
	rest := s.text[s.at:]
	switch r, size := utf8.DecodeRuneInString(rest); {
	case unicode.IsSpace(r):
		s.at += size
	case strings.HasPrefix(rest, "//") && (s.script || !strings.HasPrefix(rest, "//go:")):
		s.comment(until(rest, "\n"))
	case strings.HasPrefix(rest, "/*"):
		s.comment(len("/*") + until(rest[len("/*"):], "*/") + len("*/"))
	case r == '"', r == '\'':
		s.quoted(rest[0])
	case r == '`':
		s.long()
	case r == '/' && s.script && s.wantsValue():
		s.pattern()
	case !s.script && (s.at == 0 || s.text[s.at-1] == '\n') && imports.MatchString(rest):
		s.at += len(imports.FindString(rest))
	default:
		if last := len(s.code) - 1; last >= 0 && s.code[last].text == "," && strings.ContainsRune(")]}", r) {
			s.code = s.code[:last]
		}
		s.piece()
	}
}

func until(text, mark string) int {
	if at := strings.Index(text, mark); at >= 0 {
		return at
	}
	return len(text)
}

func inWord(r rune) bool {
	return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func length(text string, more func(rune) bool) int {
	r, size := utf8.DecodeRuneInString(text)
	if !more(r) {
		return size
	}
	if end := strings.IndexFunc(text, func(r rune) bool { return !more(r) }); end >= 0 {
		return end
	}
	return len(text)
}

func (s *scanner) take(n int) {
	end := min(len(s.text), s.at+n)
	s.code = append(s.code, token{s.text[s.at:end], s.at})
	s.at = end
}

func (s *scanner) piece() { s.take(length(s.text[s.at:], inWord)) }

func (s *scanner) comment(n int) {
	kept, end := s.code, min(len(s.text), s.at+n)
	s.code = s.notes
	for s.at < end {
		if r, size := utf8.DecodeRuneInString(s.text[s.at:]); unicode.IsSpace(r) {
			s.at += size
			continue
		}
		s.piece()
	}
	s.code, s.notes = kept, s.code
}

func (s *scanner) inside(escapes bool) {
	rest := s.text[s.at:]
	if escapes && rest[0] == '\\' && len(rest) > 1 {
		_, size := utf8.DecodeRuneInString(rest[1:])
		s.take(1 + size)
		return
	}
	if r, _ := utf8.DecodeRuneInString(rest); unicode.IsSpace(r) {
		s.take(length(rest, unicode.IsSpace))
		return
	}
	s.piece()
}

func (s *scanner) quoted(quote byte) {
	s.take(1)
	for s.at < len(s.text) && s.text[s.at] != '\n' {
		last := s.text[s.at] == quote
		if s.inside(true); last {
			return
		}
	}
}

func (s *scanner) long() {
	s.take(1)
	for s.at < len(s.text) {
		switch rest := s.text[s.at:]; {
		case rest[0] == '`':
			s.take(1)
			return
		case s.script && strings.HasPrefix(rest, "${"):
			s.filled()
		default:
			s.inside(s.script)
		}
	}
}

func (s *scanner) filled() {
	s.take(len("${"))
	for depth := 0; s.at < len(s.text); {
		switch s.text[s.at] {
		case '{':
			depth++
		case '}':
			if depth--; depth < 0 {
				s.take(1)
				return
			}
		}
		s.next()
	}
}

var beforeValue = []string{"return", "typeof", "instanceof", "in", "of", "new", "delete", "void", "throw", "case", "do", "else", "yield", "await"}

func (s *scanner) wantsValue() bool {
	if len(s.code) == 0 {
		return true
	}
	last := s.code[len(s.code)-1].text
	if r, _ := utf8.DecodeRuneInString(last); inWord(r) {
		return slices.Contains(beforeValue, last)
	}
	return !strings.ContainsAny(last, ")]}\"'`")
}

var pattern = regexp.MustCompile(`\A/(?:[^\\/\[\n]|\\[^\n]|\[(?:[^\\\]\n]|\\[^\n])*\])+/`)

func (s *scanner) pattern() {
	end := s.at + max(1, len(pattern.FindString(s.text[s.at:])))
	for s.at < end {
		s.inside(end > s.at+1)
	}
}

func bare(name, text string) string {
	code, _ := scan(name, text)
	return plain(code)
}

func plain(list []token) string {
	var out strings.Builder
	for _, t := range list {
		out.WriteString(t.text)
		out.WriteByte(' ')
	}
	return out.String()
}
