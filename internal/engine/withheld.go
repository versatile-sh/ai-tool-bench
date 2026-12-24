package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"unicode/utf8"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Withheld starts the name of a text that was measured and is not published.
const Withheld = "withheld/"

var (
	address  = regexp.MustCompile(`[A-Za-z0-9](?:[A-Za-z0-9._%+-]*[A-Za-z0-9])?@(?:[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?\.)+[A-Za-z]{2,}`)
	nobody   = regexp.MustCompile(`(?i)^(?:contact|info|support|security|git|no-?reply)@|[@.](?:example\.(?:com|net|org)|example|test|invalid|localhost)$|@users\.noreply\.github\.com$`)
	checksum = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// NamesPerson reports whether a text holds the e-mail address of a person, so that it must not be published.
func NamesPerson(text string) bool {
	return slices.ContainsFunc(address.FindAllString(text, -1), func(one string) bool { return !nobody.MatchString(one) })
}

func (e Evidence) add(name, text string) result.Text {
	delete(e, name)
	out := described(text)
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

func (e Evidence) read(stored *result.Text) (text string, known bool, err error) {
	if stored.Withheld != "" {
		if stored.File != "" || stored.Characters == 0 || !checksum.MatchString(stored.SHA256) {
			return "", false, errors.New("a withheld text needs its size and its SHA-256, and no file; run the case again")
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
	*stored = e.add(name, text)
	return text, true, nil
}
