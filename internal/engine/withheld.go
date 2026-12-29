package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Withheld starts the name of a text that was measured and is not published.
const Withheld = "withheld/"

const (
	person  = `[A-Za-z0-9](?:[A-Za-z0-9._%+-]*[A-Za-z0-9])?`
	domain  = `(?:[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?\.)+[A-Za-z]{2,}`
	border  = `\t|[ \t]{2,}|[ \t]?[|│]`
	goesOn  = `([/@(_]?)`
	endings = `com net org edu gov info biz io dev app ai co me tv ar at au be br ca ch cl cn cz de dk ee es eu fi fr gr hr hu id ie il in ` +
		`ir is it jp kr lt lv mx my nl no nz pe pt ro ru se sg si sk th tr tw ua uk us uy vn za`
)

var (
	address  = regexp.MustCompile(person + `@` + domain)
	nobody   = regexp.MustCompile(`(?i)^(?:contact|info|support|security|git|no-?reply)@|[@.](?:example\.(?:com|net|org)|example|test|invalid|localhost)$|@users\.noreply\.github\.com$`)
	checksum = regexp.MustCompile(`^[0-9a-f]{64}$`)

	spaced  = regexp.MustCompile(`(` + person + `)[ \t]*@[ \t]*(` + domain + `)` + goesOn)
	above   = regexp.MustCompile(`(` + person + `@)[ \t]|(` + person + `(?:@[A-Za-z0-9.-]*)?)(?:` + border + `|[ \r]*$)`)
	below   = regexp.MustCompile(`(?:^|` + border + `)([^A-Za-z0-9@]*?)([.@]?[A-Za-z0-9][A-Za-z0-9.-]*)` + goesOn)
	version = regexp.MustCompile(`(?i)@(?:v?[0-9]+\.[0-9.]*[0-9]|latest|next)$`)
	usual   = regexp.MustCompile(`(?i)\.(?:` + strings.ReplaceAll(endings, " ", "|") + `)$`)
)

// NamesPerson reports whether a text holds the e-mail address of a person, in one piece or broken in two.
func NamesPerson(text string) bool {
	someone := func(one string) bool { return !nobody.MatchString(one) }
	return slices.ContainsFunc(address.FindAllString(text, -1), someone) || slices.ContainsFunc(mended(text), someone)
}

func mended(text string) []string {
	var out []string
	last := ""
	for line := range strings.SplitSeq(text, "\n") {
		if strings.Contains(line, "@") {
			for _, m := range spaced.FindAllStringSubmatch(line, -1) {
				if one := m[1] + "@" + m[2]; m[3] == "" && usual.MatchString(one) {
					out = append(out, one)
				}
			}
		}
		if strings.Contains(last, "@") || strings.Contains(line, "@") {
			out = append(out, rejoined(last, line)...)
		}
		last = line
	}
	return out
}

func rejoined(line, next string) []string {
	var out []string
	starts := below.FindAllStringSubmatch(next, -1)
	for _, m := range above.FindAllStringSubmatch(line, -1) {
		head := m[1] + m[2]
		if address.FindString(head) == head || version.MatchString(head) {
			continue
		}
		for _, start := range starts {
			whole := head + start[2]
			one := address.FindString(whole)
			if strings.Count(whole, "@") != 1 || len(one) <= len(head) || !strings.HasPrefix(whole, one) || one == whole && start[3] != "" {
				continue
			}
			dots := strings.Contains(start[1], ".") && strings.Trim(start[1], ". ") == ""
			if strings.HasSuffix(head, "@") || dots && strings.Contains(head, "@") || usual.MatchString(one) {
				out = append(out, one)
			}
		}
	}
	return out
}

func (e Evidence) add(name, text string, closed bool) result.Text {
	delete(e, name)
	out := described(text)
	if closed {
		e[Withheld+name], out.Withheld = text, result.Closed
		return out
	}
	if NamesPerson(text) {
		e[Withheld+name], out.Withheld = text, result.NamesPerson
		return out
	}
	e[name], out.File = text, name
	return out
}

func described(text string) result.Text {
	sum := sha256.Sum256([]byte(text))
	return result.Text{Characters: utf8.RuneCountInString(text), SHA256: hex.EncodeToString(sum[:])}
}

func (e Evidence) read(stored *result.Text, closed bool) (text string, known bool, err error) {
	if stored.Withheld != "" {
		if stored.File != "" || stored.Characters == 0 || !checksum.MatchString(stored.SHA256) {
			return "", false, errors.New("a withheld text needs its size and its SHA-256, and no file; run the case again")
		}
		if (stored.Withheld == result.Closed) != closed {
			return "", false, fmt.Errorf("a text is withheld because it %s, and the case says something else; run the case again", stored.Withheld)
		}
		return "", false, nil
	}
	name := stored.File
	if text, known = e[name]; !known {
		return "", false, fmt.Errorf("the text %s is not stored; run the case again", name)
	}
	if described(text).SHA256 != stored.SHA256 {
		return "", false, fmt.Errorf("the text %s is not the one that was measured; run the case again", name)
	}
	*stored = e.add(name, text, closed)
	return text, true, nil
}
