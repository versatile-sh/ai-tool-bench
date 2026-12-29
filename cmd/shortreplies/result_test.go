package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func TestThePageHasTheNumbersOfBothParts(t *testing.T) {
	root, err := repo.Root()
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(root, "sessions/short-replies/README.md"))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(root, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), "```text\n"+out.String()+"```") {
		t.Errorf("the page does not have what the program prints:\n%s", out.String())
	}
	var rows []map[string]any
	for _, name := range []string{"short-replies-questions", "short-replies-services"} {
		raw, err := os.ReadFile(filepath.Join(root, "cases", name, "measures.json"))
		if err != nil {
			t.Fatal(err)
		}
		var part []map[string]any
		if err := json.Unmarshal(raw, &part); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, part...)
	}
	tool := "caveman"
	for title, field := range map[string]string{"Total time": "total_ms", "Price of a session": "cost_usd", "Output tokens": "output_tokens"} {
		line := "| " + title + " |"
		for _, pair := range [][2]string{{tool, plain}, {ours, plain}, {ours, tool}} {
			c := stats.CompareRuns(inRounds(rows, field, pair[0], pair[1]), lower, manifest.SmallestChange, false)
			line += fmt.Sprintf(" %+.1f%% (%+.1f%% to %+.1f%%) |", c.GeomeanChangePct, c.CI95Pct[0], c.CI95Pct[1])
		}
		if !strings.Contains(string(page), line) {
			t.Errorf("the page does not have\n%s", line)
		}
	}
}

func inRounds(rows []map[string]any, field, candidate, reference string) (runs []stats.Used) {
	at := map[string]int{}
	for _, r := range rows {
		round := fmt.Sprint(r["task"], " ", r["run"])
		i, known := at[round]
		if !known {
			i = len(runs)
			family, _ := r["library"].(string)
			if family == "" {
				family = r["task"].(string)
			}
			at[round], runs = i, append(runs, stats.Used{Job: r["task"].(string), Family: family})
		}
		value, ok := r[field].(float64)
		switch {
		case ok && r["arm"] == candidate:
			runs[i].Candidate = &value
		case ok && r["arm"] == reference:
			runs[i].Reference = &value
		}
	}
	return runs
}
