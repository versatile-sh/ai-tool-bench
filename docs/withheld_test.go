package docs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func withoutTheirReason(c manifest.Case, items []result.Item) (wrong []string, held int) {
	closed := map[string]bool{}
	for _, item := range c.Items {
		closed[item.ID] = item.Closed
	}
	for _, item := range items {
		texts := []result.Text{}
		for _, side := range item.Texts {
			texts = append(texts, side.Value...)
		}
		for _, printed := range item.Returned {
			texts = append(texts, printed.Value)
		}
		for _, text := range texts {
			why := result.NamesPerson
			if closed[item.ID] {
				why = result.Closed
			}
			if text.Withheld != "" {
				held++
			}
			if text.Withheld != why && (text.Withheld != "" || closed[item.ID]) {
				wrong = append(wrong, item.ID+": "+text.SHA256+" says "+text.Withheld)
			}
		}
	}
	return wrong, held
}

func TestEveryTextThatIsLeftOutHasTheReasonOfItsCase(t *testing.T) {
	files, err := filepath.Glob("../cases/*/case.toml")
	if err != nil || len(files) == 0 {
		t.Fatal(len(files), err)
	}
	all := 0
	for _, file := range files {
		c, err := manifest.Load(filepath.Dir(file))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join("../results", c.ID+".json"))
		if os.IsNotExist(err) {
			continue
		}
		var published result.Result
		if err == nil {
			err = json.Unmarshal(raw, &published)
		}
		if err != nil {
			t.Fatal(c.ID, err)
		}
		wrong, held := withoutTheirReason(c, published.Items)
		all += held
		for _, one := range wrong {
			t.Errorf("%s, %s; measure the case again", c.ID, one)
		}
	}
	if all < 50 {
		t.Errorf("only %d texts that are left out were found", all)
	}
}

func TestAReasonFromBeforeTheCaseWasClosedIsFound(t *testing.T) {
	for _, one := range []struct {
		closed bool
		text   result.Text
		wrong  int
	}{
		{true, result.Text{Withheld: result.Closed}, 0},
		{true, result.Text{Withheld: result.NamesPerson}, 1},
		{true, result.Text{File: "a.txt"}, 1},
		{false, result.Text{Withheld: result.NamesPerson}, 0},
		{false, result.Text{Withheld: result.Closed}, 1},
		{false, result.Text{File: "a.txt"}, 0},
	} {
		c := manifest.Case{Items: []manifest.Item{{ID: "a", Closed: one.closed}}}
		item := result.Item{ID: "a"}
		item.Texts.Set("raw", []result.Text{one.text})
		if wrong, _ := withoutTheirReason(c, []result.Item{item}); len(wrong) != one.wrong {
			t.Errorf("closed %t, %+v: %q", one.closed, one.text, wrong)
		}
	}
}
