package docs

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

type declaration struct {
	ID, Function, Apart, Short, Note string
	Harness                          struct{ Judge, Quality string }
	Arms                             []struct {
		Name, Plain, Sentence, Asks, Pasted string
		Tool                                struct {
			Name, Version, SHA256 string
			NotCounted            string `toml:"not_counted"`
		}
	}
}

func (d declaration) says() map[string]string {
	all := map[string]string{"function": d.Function, "short": d.Short, "note": d.Note, "judge": d.Harness.Judge, "quality": d.Harness.Quality}
	for _, arm := range d.Arms {
		all[arm.Name+" plain"], all[arm.Name+" sentence"] = arm.Plain, arm.Sentence
		all[arm.Name+" asks"], all[arm.Name+" pasted"] = arm.Asks, arm.Pasted
		all[arm.Name+" tool"] = arm.Tool.Name + " " + arm.Tool.Version + " " + arm.Tool.SHA256 + " " + arm.Tool.NotCounted
	}
	return all
}

func TestAPublishedRecordingNamesItsWaysAsItsDeclarationDoes(t *testing.T) {
	compared := 0
	for _, pattern := range []string{"sessions/*case.toml", "sessions/reading/cases/*.toml"} {
		files, err := filepath.Glob(filepath.Join("..", filepath.FromSlash(pattern)))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			var declared, published declaration
			if _, err := toml.DecodeFile(file, &declared); err != nil {
				t.Fatal(err)
			}
			place := filepath.Join("..", "cases", declared.ID, "case.toml")
			if _, err := os.Stat(place); os.IsNotExist(err) {
				continue
			}
			if _, err := toml.DecodeFile(place, &published); err != nil {
				t.Fatal(err)
			}
			if published.Apart != "" {
				continue
			}
			compared++
			if !maps.Equal(declared.says(), published.says()) {
				t.Errorf("%s and %s differ, and the next publication would lose the difference:\n%v\n%v", file, place, declared.says(), published.says())
			}
		}
	}
	if compared < 5 {
		t.Errorf("only %d recordings were compared", compared)
	}
}

type described struct {
	Title, Short, Note, Question, Limits, Function, Apart string
	Harness                                               map[string]any
	Arms                                                  []struct {
		Name, Why string
		Tool      struct{ Name string }
	}
	Comparisons []struct{ Thesis string }
}

func (d described) says() string {
	all := []string{d.Title, d.Short, d.Note, d.Question, d.Limits, d.Function, d.Apart}
	for _, one := range d.Harness {
		all = append(all, fmt.Sprint(one))
	}
	for _, arm := range d.Arms {
		all = append(all, arm.Why)
	}
	for _, one := range d.Comparisons {
		all = append(all, one.Thesis)
	}
	return strings.Join(all, " ")
}

// A text of a case can send people to another test, and that one has to exist. A word with a dash is taken for the name of
// a test when a test begins with the same part, as long as no tool and no side has this name.
func TestEveryTestThatACaseNamesExists(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "cases", "*", "case.toml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no case: %v", err)
	}
	cases, begins, known := map[string]described{}, map[string]bool{}, map[string]bool{}
	for _, file := range files {
		var is described
		if _, err := toml.DecodeFile(file, &is); err != nil {
			t.Fatal(err)
		}
		id := filepath.Base(filepath.Dir(file))
		first, _, _ := strings.Cut(id, "-")
		cases[id], begins[first], known[id] = is, true, true
		for _, arm := range is.Arms {
			known[arm.Name], known[arm.Tool.Name] = true, true
		}
	}
	for id, is := range cases {
		for _, word := range regexp.MustCompile(`[\w/@.-]*\w-\w[\w/@.-]*`).FindAllString(is.says(), -1) {
			word = strings.TrimRight(word, ".")
			if first, _, _ := strings.Cut(word, "-"); begins[first] && !known[word] && !strings.ContainsAny(word, "/@") {
				t.Errorf("the case %s names %s, and there is no such test", id, word)
			}
		}
	}
}
