package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
)

func TestThePageForAPersonIsAsItsTextSays(t *testing.T) {
	t.Chdir(filepath.Join("..", ".."))
	raw, err := os.ReadFile("sessions/readings/README.md")
	if err != nil {
		t.Fatal(err)
	}
	command := regexp.MustCompile(`(?m)^go run \./cmd/evals sheet (.+)$`).FindSubmatch(raw)
	if command == nil {
		t.Fatal("the page has no command for the sheet")
	}
	out := t.TempDir()
	if err := sheet(strings.Fields(strings.Replace(string(command[1]), "<new folder>", out, 1))); err != nil {
		t.Fatal(err)
	}
	var key blind.Key
	file, err := os.ReadFile(filepath.Join(out, "key.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(file, &key); err != nil {
		t.Fatal(err)
	}
	jobs := map[string]bool{}
	for _, one := range key.Answers {
		jobs[one.Job] = true
	}
	want := fmt.Sprintf("%d of the %d answers come from recordings, and the readers decided about them. The other %d were written on purpose", len(key.Verdicts(false)), len(key.Answers), len(key.Verdicts(true)))
	if !strings.Contains(string(raw), want) || len(jobs) != 8 {
		t.Errorf("the page has to say %q, and there are %d jobs", want, len(jobs))
	}
}
