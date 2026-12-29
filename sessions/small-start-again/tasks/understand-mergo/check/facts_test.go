//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"

	"dario.cat/mergo"
	"dario.cat/mergo/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

type settings struct {
	Port   int
	Limits map[string]int
}

func TestFieldKeepsItsValue(t *testing.T) {
	now := settings{Port: 8080, Limits: map[string]int{"retries": 3}}
	if err := mergo.Merge(&now, settings{Port: 0, Limits: map[string]int{"retries": 0}}, mergo.WithOverride); err != nil {
		t.Fatal(err)
	}
	if now.Port != 8080 || now.Limits["retries"] != 0 {
		t.Fatalf("the question has another answer now: %+v", now)
	}
	says(t, "that the field keeps its value", `\b(struct|field|port)\b[^\n]{0,160}\b(keep\w*|kept|stay\w*|unchanged|not|n't|ignor\w*|skip\w*|remain\w*|8080|untouched|left)\b|\b(keep\w*|kept|ignor\w*|skip\w*|8080)\b[^\n]{0,100}\b(struct|field|port)`)
}

func TestMapEntryBecomesZero(t *testing.T) {
	says(t, "that the entry of the map becomes zero", `\b(maps?|key|entr(y|ies)|retries)\b[^\n]{0,160}\b(0|zero|overwrit\w*|overrid\w*|replac\w*|set|becomes?|wins?|copied)\b`)
}
