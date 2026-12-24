package audit

import (
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/facts"
)

func TestPreviewed(t *testing.T) {
	content := strings.Repeat("a", 40_000)
	want := "Output too large (39.1KB). Full output saved to: /home/user/.claude/projects/-home-user-project/0123456789abcdef/tool-results/output.txt\n\n" +
		"Preview (first 2KB):\n" + strings.Repeat("a", 2000) + "\n...\n"
	if got, ok := (published{content: content}).previewed(); !ok || got != want {
		t.Errorf("got %q", got)
	}
	size := 40_000.0
	if got, ok := (published{content: content[:30_000], cut: true, bytes: &size}).previewed(); !ok || got != want {
		t.Errorf("published cut: got %q", got)
	}
	if _, ok := (published{content: content[:30_000], cut: true}).previewed(); ok {
		t.Error("a cut text without its size cannot be previewed")
	}
	if (published{content: strings.Repeat("é", 30_000)}).long() {
		t.Error("30,000 characters are not too many, whatever their bytes")
	}
}

func TestFactsAfterCut(t *testing.T) {
	lines := []string{"start: 1\n", strings.Repeat("x", 5000), "\nmiddle: 1\n", strings.Repeat("x", 30_000), "\nfinish: 1\n"}
	original := strings.Join(lines, "")
	short := "start middle finish\n"
	wanted, err := facts.Wanted(`^(\w+): 1`, original)
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string][]published{"raw": {{content: original}}, "tool": {{content: short}}}
	shown := func(rawAfterPreview float64) node {
		return node{seen: map[string]bool{}, value: map[string]any{
			"facts_after_cut": map[string]any{
				hostCutMetric: map[string]any{"wanted": 3.0, "raw": 2.0, "tool": 3.0},
				previewMetric: map[string]any{"wanted": 3.0, "raw": rawAfterPreview, "tool": 3.0},
			},
			"facts_shared": map[string]any{
				hostCutMetric: map[string]any{"tool vs raw": 2.0},
				previewMetric: map[string]any{"tool vs raw": 1.0},
			},
		}}
	}
	for raw, different := range map[float64]int{1: 0, 2: 1} {
		a := &auditor{
			report: newReport("cuts"), sizes: []metricSpec{{Name: "tokens"}, {Name: hostCutMetric}, {Name: previewMetric}},
			arms: []armSpec{{Name: "raw", Role: "baseline"}, {Name: "tool", Role: "candidate"}},
		}
		a.spec.Comparisons = []comparisonSpec{{Arm: "tool", Against: "raw"}}
		a.factsAfterCut(shown(raw), wanted, texts, &item{})
		if a.report.Checked != 8 || len(a.report.Differences) != different {
			t.Errorf("%v after the preview: checked %d, differences %q", raw, a.report.Checked, a.report.Differences)
		}
	}
}
