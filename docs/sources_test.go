package docs

import (
	"regexp"
	"strings"
	"testing"
)

var source = regexp.MustCompile(`(?m)^\*\*.*\]\(.*\n(?:- .*\n?)*`)

func bare(address string) string {
	address, _, _ = strings.Cut(address, "#")
	return address
}

func TestEverySourceSaysWhatSpeaksAgainstIt(t *testing.T) {
	_, list, _ := strings.Cut(text(t, "docs/SOURCES.md"), "\n## ")
	entries := source.FindAllString(list, -1)
	if len(entries) < 30 {
		t.Fatalf("only %d sources", len(entries))
	}
	for _, one := range entries {
		lines := strings.Split(strings.TrimSpace(one), "\n")
		if len(lines) != 3 || !strings.HasPrefix(lines[1], "- **We take:** ") || !strings.HasPrefix(lines[2], "- **Against us:** ") {
			t.Errorf("%.80s: needs one line for what we take and one for what speaks against us", lines[0])
		}
		if !strings.Contains(lines[0], `"read 20`) {
			t.Errorf("%.80s: has no day", lines[0])
		}
	}
}

func TestEverySourceOfAPageStandsInTheList(t *testing.T) {
	listed := map[string]bool{}
	for _, r := range references(text(t, "docs/SOURCES.md")) {
		listed[bare(r.address)] = true
	}
	for _, page := range proved {
		for _, r := range references(text(t, page)) {
			if dated.MatchString(r.say) && !listed[bare(r.address)] {
				t.Errorf("%s:%d: %s is not in docs/SOURCES.md", page, r.line, r.address)
			}
		}
	}
}
