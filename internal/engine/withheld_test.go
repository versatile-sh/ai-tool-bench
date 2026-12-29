package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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

func besideEachOther(line string, width int) string {
	var out strings.Builder
	for mark := " 4"; line != ""; mark = " ." {
		part := line[:min(width, len(line))]
		line = line[len(part):]
		fmt.Fprintf(&out, "%s %-*s  %s %s\n", mark, width, part, mark, part)
	}
	return out.String()
}

func TestAnAddressIsFoundWhereverAToolBreaksIt(t *testing.T) {
	t.Parallel()
	for _, one := range []struct{ line, before string }{
		{"authors = [\"Ada Lovelace <ada.l" + at + "engines.dev>\"]", ""},
		{"authors = [\"Ada Lovelace <ada.l" + at + "mail.engines.consulting>\"]", at},
	} {
		for width := 24; width <= len(one.line); width++ {
			seen := one.before == "" || !strings.HasPrefix(one.line[width:], one.before)
			if got := NamesPerson(besideEachOther(one.line, width)); got != seen {
				t.Errorf("two columns of %d signs: got %v want %v\n%s", width, got, seen, besideEachOther(one.line, width))
			}
		}
	}
	line := "Written by Ada Lovelace <ada.l" + at + "engines.dev>, London"
	for width := 24; width <= len(line); width++ {
		for name, text := range map[string]string{
			"a line":   line[:width] + "\n" + line[width:],
			"a table":  "| 1 | " + line[:width] + " | yes |\n|   | " + line[width:] + " | |\n",
			"a quote":  "> " + line[:width] + "\r\n> " + line[width:] + "\r\n",
			"a number": "12\t" + line[:width] + "\n13\t" + line[width:],
		} {
			if !NamesPerson(text) {
				t.Errorf("%s: not found in\n%s", name, text)
			}
		}
	}
	for _, text := range []string{"ada " + at + " engines.dev", "ada" + at + " engines.dev", "ada\t" + at + "engines.dev", "ada   " + at + "   engines.co.uk,"} {
		if !NamesPerson(text) {
			t.Errorf("with spaces: not found in %q", text)
		}
	}
}

func TestAPackageOrADecoratorIsNoBrokenAddress(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"40         uses: ossf/scorecard-action" + at + "  40         uses: ossf/scorecard-action" + at + "\n.. f49aabe0b5af0936a0987cfb85d86b75731b  .. 4eaacf0543bb3f2c246792bd56e8cdeffafb\n.. 0186 # v2.4.1  .. 205a # v2.4.3\n",
		"go install engines.dev/tool" + at + "latest\nREADME.md\tthe first line",
		"react" + at + "18.2.0\nsocket.io" + at + "4.7.2\nengine.io" + at + "6.5.4\n",
		"react" + at + "18.2.0\nengine.io is another one",
		"  126     " + at + "app.route('/')",
		"it was decorated without using " + at + "functools.wraps.",
		"    " + at + "staticmethod\n    " + at + "abc.abstractmethod\n    def handle",
		"npm install " + at + "socket.io/component-emitter",
		"panic " + at + " main.go:12",
		"in a file and pass " + at + "args.txt",
		"see " + at + "README.md",
		"info" + at + "\nengines.dev",
		"ada" + at + "\nexample.com",
		"git " + at + " github.com",
		"ada" + at + "engines.test\nengines.dev",
		"HEAD" + at + "{1}\nengines.dev",
	} {
		if NamesPerson(text) {
			t.Errorf("no address of a person in %q", text)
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

func TestTheTextsOfAClosedItemAreMeasuredAndNotPublished(t *testing.T) {
	t.Parallel()
	open := tool{run: "grep needle in.txt", input: "hay\nneedle\n", item: "facts = '^(needle.*)$'"}
	shown, published := open.must(t)
	closed := open
	closed.item += "\nclosed_texts = true"
	r, texts := closed.must(t)
	again, err := Settle(closed.load(t), shown, published)
	if err != nil {
		t.Fatal(err)
	}
	for name, one := range map[string]result.Result{"measured": r, "published before": again} {
		for _, side := range one.Items[0].Texts {
			if text := side.Value[0]; text.Withheld != result.Closed || text.File != "" || text.Characters == 0 {
				t.Errorf("%s, %s: %+v", name, side.Key, text)
			}
		}
	}
	for _, all := range []Evidence{texts, published} {
		if len(all) != 2 || all[Withheld+"one.raw.txt"] != open.input {
			t.Errorf("got the texts %q", all)
		}
	}
	if wanted, _ := r.Items[0].Facts.Get("wanted"); wanted != 1 {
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
		"no hash":       func(x *result.Text) { x.SHA256 = "" },
		"a short hash":  func(x *result.Text) { x.SHA256 = x.SHA256[:63] },
		"no size":       func(x *result.Text) { x.Characters = 0 },
		"a file too":    func(x *result.Text) { x.File = "one.raw.txt" },
		"no reason":     func(x *result.Text) { x.Withheld = "" },
		"no closed one": func(x *result.Text) { x.Withheld = result.Closed },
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
