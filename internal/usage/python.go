package usage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
)

func dictionary(text string) (map[string]string, bool) {
	p := &literal{rest: strings.TrimSpace(text)}
	if !p.take("{") {
		return nil, false
	}
	out := map[string]string{}
	for !p.take("}") {
		key, ok := p.text()
		if !ok || !p.take(":") {
			return nil, false
		}
		if value, isText := p.text(); isText {
			out[key] = value
		} else if !p.skip() {
			return nil, false
		}
		p.take(",")
	}
	return out, p.rest == ""
}

type literal struct{ rest string }

func (p *literal) take(mark string) bool {
	after, ok := strings.CutPrefix(strings.TrimLeft(p.rest, " \t\r\n"), mark)
	if ok {
		p.rest = after
	}
	return ok
}

func (p *literal) text() (string, bool) {
	s := strings.TrimLeft(p.rest, " \t\r\n")
	if s == "" || (s[0] != '\'' && s[0] != '"') {
		return "", false
	}
	quote := s[0]
	var out strings.Builder
	for s = s[1:]; s != ""; {
		if s[0] == quote {
			p.rest = s[1:]
			return out.String(), true
		}
		r, _, tail, err := strconv.UnquoteChar(s, quote)
		if err != nil {
			return "", false
		}
		out.WriteRune(r)
		s = tail
	}
	return "", false
}

func (p *literal) skip() bool {
	for depth := 0; p.rest != ""; {
		if _, ok := p.text(); ok {
			continue
		}
		c := p.rest[0]
		if depth == 0 && (c == ',' || c == '}') {
			return true
		}
		switch c {
		case '{', '[', '(':
			depth++
		case '}', ']', ')':
			depth--
		}
		p.rest = p.rest[1:]
	}
	return false
}

func dumped(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "null"
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var out strings.Builder
	write(&out, d)
	return out.String()
}

func write(out *strings.Builder, d *json.Decoder) {
	token, err := d.Token()
	if err != nil {
		return
	}
	switch v := token.(type) {
	case json.Delim:
		writeInside(out, d, v)
	case string:
		quoted(out, v)
	case nil:
		out.WriteString("null")
	default:
		fmt.Fprint(out, v)
	}
}

func writeInside(out *strings.Builder, d *json.Decoder, open json.Delim) {
	out.WriteString(open.String())
	for i := 0; d.More(); i++ {
		if i > 0 {
			out.WriteString(", ")
		}
		write(out, d)
		if open == '{' {
			out.WriteString(": ")
			write(out, d)
		}
	}
	if end, err := d.Token(); err == nil {
		fmt.Fprint(out, end)
	}
}

func quoted(out *strings.Builder, text string) {
	short := map[rune]string{'"': `\"`, '\\': `\\`, '\n': `\n`, '\r': `\r`, '\t': `\t`, '\b': `\b`, '\f': `\f`}
	out.WriteByte('"')
	for _, r := range text {
		switch s, ok := short[r]; {
		case ok:
			out.WriteString(s)
		case r >= 0x20 && r < 0x7f:
			out.WriteRune(r)
		case r > 0xffff:
			high, low := utf16.EncodeRune(r)
			fmt.Fprintf(out, `\u%04x\u%04x`, high, low)
		default:
			fmt.Fprintf(out, `\u%04x`, r)
		}
	}
	out.WriteByte('"')
}
