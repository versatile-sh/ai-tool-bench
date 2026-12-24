package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestTheKeyOfASheetFollowsTheReadersAndNotTheCheck(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, content any) {
		raw, err := result.JSON(content)
		if text, ok := content.(string); ok {
			raw = []byte(text)
		}
		if err == nil {
			err = os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name), raw, 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	write("truth/job.md", "the truth\n")
	write("case/recording.json", `{"tasks": {"job": {"requests": [{"id": "1", "text": "why?"}]}}, "sessions": [
		{"task": "job", "status": "ended", "request": {"id": "1"}, "reply": "yes, because", "correct": false},
		{"task": "job", "status": "ended", "request": {"id": "1"}, "reply": "nobody read this", "correct": true}]}`)
	said := []blind.Reading{{Reader: blind.First, Right: true, Reason: "r"}, {Reader: blind.Second, Right: true, Reason: "r"}}
	text := blind.Written{File: "f", SHA256: "s"}
	write("case/readings.json", blind.Readings{
		Guide: text, Truths: map[string]blind.Written{"job": text}, Date: "2026-12-24", Readers: map[string]string{blind.First: "one", blind.Second: "two"},
		Answers: []blind.Decision{{ID: blind.ID("job", "why?", "yes, because"), Task: "job", Right: true, Readings: said}},
	})
	pools, err := pooled([]string{filepath.Join(dir, "case")}, nil, filepath.Join(dir, "truth"), "")
	if err != nil || len(pools) != 1 || len(pools[0]) != 1 || !pools[0][0].Passed || pools[0][0].Outside {
		t.Errorf("%+v %v", pools, err)
	}
}
