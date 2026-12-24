package engine

import (
	"regexp"
	"testing"
)

func TestAFactIsVisibleOnlyAsAWholeWord(t *testing.T) {
	const commits = "commit 2c1b30d0503c\nfile app.py:12: x\n"
	for name, c := range map[string]struct {
		pattern, original, text string
		want                    bool
	}{
		"the same word":                          {`(server\.go)`, "server.go\n", "a server.go b", true},
		"the end of a longer word":               {`(server\.go)`, "server.go\n", "apiserver.go", false},
		"the start of a longer word":             {`(test_a)`, "test_a\n", "test_ab", false},
		"a piece of a longer number":             {`(\d+)`, "12\n", "3123", false},
		"a longer word first, the word after it": {`(server\.go)`, "server.go\n", "apiserver.go server.go", true},
		"a letter with an accent is a letter":    {`(caf)`, "caf\n", "café", false},
		"a sign beside the word":                 {`(\d+)`, "12\n", "(12)", true},
		"a fact that ends with a sign":           {`(run\()`, "run(\n", "run(x", true},
		"a short commit id":                      {`^commit (\w{7})`, commits, "2c1b30d050 title", true},
		"a short commit id inside another":       {`^commit (\w{7})`, commits, "ff2c1b30d050 title", false},
		"the original always shows its facts":    {`^commit (\w{7})`, commits, commits, true},
		"no group means the whole match":         {`\w+\.py:\d+`, commits, "app.py:12", true},
		"another line number":                    {`(\w+\.py:\d+)`, commits, "app.py:123", false},
	} {
		facts := extract(regexp.MustCompile("(?m)"+c.pattern), c.original)
		if len(facts) != 1 || facts[0].visible(c.text) != c.want {
			t.Errorf("%s: %+v in %q should be %v", name, facts, c.text, c.want)
		}
	}
}

func TestFactsAreReadLineByLineAndCountOnce(t *testing.T) {
	facts := extract(regexp.MustCompile(`(?m)^[+]\s*(\S+)`), "+\nhidden\n+ one\n+one\n+two\n")
	if len(facts) != 2 || facts[0].text != "one" || facts[1].text != "two" {
		t.Errorf("got %+v", facts)
	}
}

func TestAFactSeenOnceInsideAWordIsNotStrictThere(t *testing.T) {
	facts := extract(regexp.MustCompile(`(ab)`), "ab\nabc\n")
	if len(facts) != 1 || !facts[0].visible("abd") || facts[0].visible("cab") {
		t.Errorf("got %+v", facts)
	}
}
