package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnlyWhatAUserOfTheOldVersionMissesIsNamed(t *testing.T) {
	old := map[string]string{"go.mod": "module example.org/list\n\ngo 1.10\n", "list.go": "package list\n\nimport \"strings\"\n\nfunc Clean(s string) string { return strings.Replace(s, \",\", \"\", -1) }\n"}
	const clean = "package list\n\nimport \"strings\"\n\nfunc Clean(s string) string { return strings.ReplaceAll(s, \",\", \"\") }\n"
	for name, one := range map[string]struct {
		before, change map[string]string
		want           string
	}{
		"the same by hand": {old, map[string]string{"list.go": strings.Replace(old["list.go"], "Clean(s", "Tidy(s", 1)}, ""},
		"a new function":   {old, map[string]string{"list.go": clean}, "strings.ReplaceAll came with Go 1.12"},
		"a new method": {old, map[string]string{"list.go": "package list\n\nimport \"time\"\n\nfunc Clean(t time.Time) int64 { return t.UnixMilli() }\n"},
			"time.Time.UnixMilli came with Go 1.17"},
		"a new field": {old, map[string]string{"list.go": "package list\n\nimport \"net/http\"\n\nfunc Clean(r *http.Request) string { return r.Pattern }\n"},
			"net/http.Request.Pattern came with Go 1.23"},
		"a new part of the language": {old, map[string]string{"list.go": "package list\n\nfunc Clean[T any](t T) T { return t }\n"}, "requires go1.18 or later"},
		"a new version in go.mod":    {old, map[string]string{"go.mod": "module example.org/list\n\ngo 1.12\n"}, "go.mod asks for Go 1.12"},
		"only in a test":             {old, map[string]string{"list_test.go": strings.Replace(clean, "Clean", "tidy", 1)}, ""},
		"only for a new version of Go": {old, map[string]string{"list.go": "//go:build go1.12\n\n" + clean, "old.go": "//go:build !go1.12\n\n" + old["list.go"]},
			""},
		"it was there before": {map[string]string{"go.mod": old["go.mod"], "list.go": clean}, map[string]string{"more.go": strings.Replace(clean, "Clean", "Tidy", 1)}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			before, after := t.TempDir(), t.TempDir()
			write(t, before, one.before)
			write(t, after, one.before)
			write(t, after, one.change)
			var out strings.Builder
			if err := run(t.Context(), &out, []string{"10", before, after}); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); (got == "") != (one.want == "") || !strings.Contains(got, one.want) {
				t.Errorf("got %q, want %q", got, one.want)
			}
		})
	}
}

func write(t *testing.T, folder string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
