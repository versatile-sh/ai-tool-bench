package docs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
)

var ourRelease = regexp.MustCompile(`https://github\.com/versatile-sh/([^/"]+)/releases/download/(v[^/"]+)/`)

func numbersOf(t *testing.T, tag string) []int {
	t.Helper()
	is := [3]int{}
	if _, err := fmt.Sscanf(tag, "v%d.%d.%d", &is[0], &is[1], &is[2]); err != nil {
		t.Fatalf("%q is no release: %v", tag, err)
	}
	return is[:]
}

func newestOfOurs(t *testing.T) map[string]string {
	t.Helper()
	var table struct{ Released string }
	raw, err := os.ReadFile("site/src/data/select-calls.json")
	if err == nil {
		err = json.Unmarshal(raw, &table)
	}
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"setsuzoku": table.Released}
}

func comesWith(t *testing.T, text string, newest map[string]string) (version string) {
	t.Helper()
	for _, found := range ourRelease.FindAllStringSubmatch(text, -1) {
		out, known := newest[found[1]]
		if !known {
			t.Errorf("nobody says which release of %s is the newest one", found[1])
		}
		if tag := numbersOf(t, found[2]); known && slices.Compare(tag, numbersOf(t, out)) > 0 && (version == "" || slices.Compare(tag, numbersOf(t, version)) > 0) {
			version = found[2]
		}
	}
	return version
}

func TestAProgramThatIsNotOutYetIsNeverShownAsReleased(t *testing.T) {
	files, err := filepath.Glob("../cases/*/case.toml")
	if err != nil || len(files) == 0 {
		t.Fatal(len(files), err)
	}
	newest := newestOfOurs(t)
	for _, file := range files {
		c, err := manifest.Load(filepath.Dir(file))
		if err != nil {
			t.Fatal(err)
		}
		text := ""
		for _, name := range []string{file, filepath.Join(filepath.Dir(file), "recording.json")} {
			raw, err := os.ReadFile(name)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			text += string(raw)
		}
		says := ""
		if c.PublicWith != "" {
			says = "v" + c.PublicWith
		}
		if want := comesWith(t, text, newest); says != want {
			t.Errorf("%s: public_with says %q, and the newest release in its inputs that is not out yet is %q", c.ID, says, want)
		}
	}
}

func TestOnlyALaterReleaseOfOursCountsAsNotOutYet(t *testing.T) {
	newest := map[string]string{"one": "v1.2.0"}
	at := func(owner, tag string) string {
		return "https://github.com/" + owner + "/one/releases/download/" + tag + "/file"
	}
	for text, want := range map[string]string{
		at("versatile-sh", "v1.2.0"):                                       "",
		at("versatile-sh", "v1.1.9"):                                       "",
		at("versatile-sh", "v1.3.0"):                                       "v1.3.0",
		at("somebody", "v1.3.0"):                                           "",
		at("versatile-sh", "v1.3.0") + " " + at("versatile-sh", "v1.10.0"): "v1.10.0",
	} {
		if got := comesWith(t, text, newest); got != want {
			t.Errorf("%s: %q", text, got)
		}
	}
}
