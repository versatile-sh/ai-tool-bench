//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/d5/tengo/v2"
	"github.com/d5/tengo/v2/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

func value(t *testing.T, script string) any {
	t.Helper()
	program, err := tengo.NewScript([]byte("out := " + script)).Run()
	if err != nil {
		t.Fatal(err)
	}
	return program.Get("out").Value()
}

func TestLengthIsInBytes(t *testing.T) {
	if n := value(t, `len("café")`); n != int64(5) {
		t.Fatalf("the question has another answer now: %v", n)
	}
	says(t, "that the length counts bytes", `\b(5|five)\b|\blen\b[^.\n]{0,80}\bbytes?\b|\bbytes?\b[^.\n]{0,40}\blen\b`)
}

func TestIndexIsInLetters(t *testing.T) {
	if c := value(t, `"café"[3]`); c != 'é' {
		t.Fatalf("the question has another answer now: %v", c)
	}
	if c := value(t, `"café"[4]`); c != nil {
		t.Fatalf("the question has another answer now: %v", c)
	}
	says(t, "that an index counts characters", `\b(characters?|chars?|runes?|code ?points?|letters?)\b`)
}
