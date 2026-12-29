package report

import (
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestAnInputOfAReleaseThatIsNotOutYetHasNoAddress(t *testing.T) {
	of := func(tag string) string { return "https://github.com/someone/tool/releases/download/" + tag + "/tool" }
	for with, want := range map[string][2]string{
		"":      {"| next | " + of("v2.0.0") + " |", "| now | " + of("v1.0.0") + " |"},
		"2.0.0": {"| next | not released yet |", "| now | " + of("v1.0.0") + " |"},
	} {
		r := samples(t)[0]
		r.PublicWith, r.Inputs = with, result.Ordered[result.Input]{}
		r.Inputs.Set("next", result.Input{Kind: "file", URL: of("v2.0.0"), SHA256: "ab"})
		r.Inputs.Set("now", result.Input{Kind: "file", URL: of("v1.0.0"), SHA256: "cd"})
		page := Page(r, nil)
		for _, row := range want {
			if !strings.Contains(page, row) {
				t.Errorf("with %q the page does not say %q", with, row)
			}
		}
	}
}
