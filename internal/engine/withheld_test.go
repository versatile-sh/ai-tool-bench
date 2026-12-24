package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const at = "@"

func TestOnlyTheAddressOfAPersonIsWithheld(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"authors = [\"Ada <ada" + at + "engines.dev>\"]":        true,
		"Author: a.b+c_d-e" + at + "mail.engines.co.uk\n":       true,
		"var x=\"ADA1" + at + "Engines.Dev\";":                  true,
		"ada" + at + "notexample.com":                           true,
		"info.ada" + at + "engines.dev":                         true,
		"user" + at + "example.com, a" + at + "x.example.org":   false,
		"ada" + at + "engines.test and b" + at + "c.invalid":    false,
		"Security" + at + "engines.dev, no-reply" + at + "x.io": false,
		"git" + at + "github.com:engines/ada.git":               false,
		"1+ada" + at + "users.noreply.github.com":               false,
		"-" + at + "pytest.fixture":                             false,
		"npm install ada" + at + "1.2.3":                        false,
		"ssh ada" + at + "localhost":                            false,
	} {
		if got := NamesPerson(text); got != want {
			t.Errorf("%q: got %v want %v", text, got, want)
		}
	}
}

func signed(t *testing.T) (c tool, person string) {
	t.Helper()
	person = "Author: Ada <ada" + at + "engines.dev>\nneedle\nneedle in a line\n"
	return tool{run: "grep -v Author in.txt", input: person, item: "facts = '^(needle.*)$'"}, person
}

func TestATextWithTheAddressOfAPersonIsDescribedAndNotPublished(t *testing.T) {
	t.Parallel()
	c, person := signed(t)
	r, texts := c.must(t)
	sum := sha256.Sum256([]byte(person))
	raw, _ := r.Items[0].Texts.Get("raw")
	if want := (result.Text{Characters: len(person), SHA256: hex.EncodeToString(sum[:]), Withheld: result.NamesPerson}); raw[0] != want {
		t.Errorf("got %+v want %+v", raw[0], want)
	}
	short, _ := r.Items[0].Texts.Get("tool")
	if short[0].File != "one.tool.txt" || texts["one.tool.txt"] != "needle\nneedle in a line\n" || short[0].Withheld != "" {
		t.Errorf("the other side is published: got %+v", short[0])
	}
	if _, published := texts["one.raw.txt"]; published || texts[Withheld+"one.raw.txt"] != person {
		t.Errorf("got the texts %q", texts)
	}
	if wanted, _ := r.Items[0].Facts.Get("wanted"); wanted != 2 {
		t.Errorf("the facts are still counted: got %v", r.Items[0].Facts)
	}
}

func TestAStoredResultHoldsWithoutItsWithheldTexts(t *testing.T) {
	t.Parallel()
	o, person := signed(t)
	c := o.load(t)
	want, texts, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	delete(texts, Withheld+"one.raw.txt")
	got, err := Settle(c, want, texts)
	if err != nil {
		t.Fatal(err)
	}
	first, _ := result.JSON(want)
	if again, _ := result.JSON(got); string(again) != string(first) {
		t.Errorf("got %s want %s", again, first)
	}

	stored := func(text result.Text) result.Result {
		r := want
		r.Items = []result.Item{want.Items[0]}
		short, _ := want.Items[0].Texts.Get("tool")
		r.Items[0].Texts = result.Ordered[[]result.Text]{{Key: "raw", Value: []result.Text{text}}, {Key: "tool", Value: short}}
		return r
	}
	raw, _ := want.Items[0].Texts.Get("raw")
	published := raw[0]
	published.File, published.Withheld = "one.raw.txt", ""
	old := Evidence{"one.raw.txt": person, "one.tool.txt": texts["one.tool.txt"]}
	got, err = Settle(c, stored(published), old)
	if err != nil {
		t.Fatal(err)
	}
	if now, _ := got.Items[0].Texts.Get("raw"); now[0] != raw[0] || old["one.raw.txt"] != "" || old[Withheld+"one.raw.txt"] != person {
		t.Errorf("a text that was published before is still there: %+v, %q", now[0], old)
	}

	for name, change := range map[string]func(*result.Text){
		"no hash":      func(x *result.Text) { x.SHA256 = "" },
		"a short hash": func(x *result.Text) { x.SHA256 = x.SHA256[:63] },
		"no size":      func(x *result.Text) { x.Characters = 0 },
		"a file too":   func(x *result.Text) { x.File = "one.raw.txt" },
		"no reason":    func(x *result.Text) { x.Withheld = "" },
	} {
		text := raw[0]
		change(&text)
		if _, err := Settle(c, stored(text), texts); err == nil || !strings.Contains(err.Error(), "run the case again") {
			t.Errorf("%s: got %v", name, err)
		}
	}
	texts["one.tool.txt"] = "edited\n"
	if _, err := Settle(c, want, texts); err == nil || !strings.Contains(err.Error(), "is not the one that was measured") {
		t.Errorf("an edited text gave %v", err)
	}
}
