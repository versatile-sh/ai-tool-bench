package repo

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var placesThatNameATool = []string{"cmd/graphify", "cmd/rewrites", "internal/ceiling", "internal/derive", "internal/manifest/check.go"}

func toolsUnderTest(t *testing.T) []string {
	t.Helper()
	names := []string{"codemod", "comby", "golangci-lint", "vxc"}
	files, err := filepath.Glob("../../results/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no results: %v", err)
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var is struct {
			Arms []struct {
				Role string
				Tool struct{ Name string }
			}
		}
		if err := json.Unmarshal(raw, &is); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for _, arm := range is.Arms {
			if arm.Role == "candidate" && arm.Tool.Name != "" {
				names = append(names, regexp.QuoteMeta(arm.Tool.Name))
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

func TestTheEngineNamesAToolOnlyWhereTheReadmeSaysSo(t *testing.T) {
	folder := regexp.MustCompile(`sessions/[\w./-]+`)
	name := regexp.MustCompile(`(?i)\b(` + strings.Join(toolsUnderTest(t), "|") + `)\b`)
	seen := map[string]bool{}
	for _, half := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join("../..", half), func(file string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(file) != ".go" || strings.HasSuffix(file, "_test.go") {
				return err
			}
			raw, err := os.ReadFile(file)
			place := strings.TrimPrefix(filepath.ToSlash(file), "../../")
			for i, line := range strings.Split(string(raw), "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "//") || !name.MatchString(folder.ReplaceAllString(line, "")) {
					continue
				}
				at := slices.IndexFunc(placesThatNameATool, func(one string) bool { return strings.HasPrefix(place, one) })
				if at < 0 {
					t.Errorf("%s:%d names a tool, and what is special about a tool belongs into its case file: %s", place, i+1, strings.TrimSpace(line))
					continue
				}
				seen[placesThatNameATool[at]] = true
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, place := range placesThatNameATool {
		if !seen[place] || !strings.Contains(string(readme), "]("+place+")") {
			t.Errorf("%s: it names a tool %t, and the README has to link to each such place and to no other", place, seen[place])
		}
	}
}
