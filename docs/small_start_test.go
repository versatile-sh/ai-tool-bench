package docs

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

const smallStart = "sessions/small-start/README.md"

func TestTheUsualJobsNeededFiveTools(t *testing.T) {
	var is struct {
		Sessions []struct {
			Trace struct{ Tools []struct{ Name string } }
		}
	}
	load(t, "cases/agent-sessions/recording.json", &is)
	in := map[string]int{}
	for _, one := range is.Sessions {
		called := map[string]bool{}
		for _, tool := range one.Trace.Tools {
			called[tool.Name] = true
		}
		for name := range called {
			in[name]++
		}
	}
	names := slices.SortedFunc(maps.Keys(in), func(a, b string) int { return cmp.Compare(in[b], in[a]) })
	if len(names) != 5 {
		t.Fatalf("the tools %v were called", in)
	}
	parts := []string{fmt.Sprintf("`%s` in %d sessions", names[0], in[names[0]])}
	for _, name := range names[1:] {
		parts = append(parts, fmt.Sprintf("`%s` in %d", name, in[name]))
	}
	says := fmt.Sprintf("In the %d published sessions with these jobs Claude called %s and %s", len(is.Sessions), strings.Join(parts[:4], ", "), parts[4])
	if !strings.Contains(text(t, smallStart), says) {
		t.Errorf("%s has to say %q", smallStart, says)
	}
}
