package blind

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestTheReadersDoNotLearnWhichMapAnAgentHad(t *testing.T) {
	rules, err := Rules(filepath.Join("..", "..", "sessions", "readings", "reword", "graphify-2.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	list := []Answer{
		{Job: "job", Text: "The call graph missed line 3. `graphify chain a b` found no path, and `tokensave_callers` reports 2."},
		{Job: "job", Text: "The Go language server's lookup failed. Serena's search matches. I skipped 4 unindexed files."},
		{Job: "job", Text: "The map is keyed by the old name, and pprof's call graph merges by function."},
	}
	id := list[0].ID()
	if changed := Reword(list, rules); changed != 2 || list[0].ID() != id {
		t.Fatalf("%d answers changed", changed)
	}
	if got := Changed(list); got != 2 {
		t.Errorf("%d answers are not the recorded ones", got)
	}
	names := regexp.MustCompile("(?i)graphify|setsuzoku|serena|tokensave|language server|call map|indexed")
	for _, a := range list {
		if names.MatchString(a.read()) {
			t.Errorf("the readers get %q", a.read())
		}
	}
	if want := "The search missed line 3. `search chain a b` found no path, and `search_callers` reports 2."; list[0].read() != want {
		t.Errorf("the readers get %q", list[0].read())
	}
	if list[2].read() != list[2].Text {
		t.Errorf("words of the code were changed: %q", list[2].read())
	}
	file := filepath.Join(t.TempDir(), "rules")
	if err := os.WriteFile(file, []byte("no tab\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Rules(file); err == nil {
		t.Error("a line without a tab is a rule")
	}
}
