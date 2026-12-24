package audit

import (
	"strings"
	"testing"
)

func TestAddressesOfPeople(t *testing.T) {
	for text, want := range map[string]bool{
		"Author: A B <a.b+c@mail.host.org>": true, "x@y.io": true, "(ab_@y.io)": false, "first_last@y.io,": true,
		"a@example.com": false, "a@docs.Example.org": false, "a@myexample.com": true, "a@example.com.br": true,
		"me@machine.localhost": false, "me@host.test": false, "me@latest": false, "lib@1.2.3": false, "a@b.c": false,
		"1+me@users.noreply.github.com": false, "me@x.users.noreply.github.com": true, "me@github.com": true,
		"git@github.com:org/repo": false, "Support@host.org": false, "no-reply@host.org": false, "supporter@host.org": true,
		"info@host.org and me@host.org": true, "@decorator.name": false, "": false,
	} {
		if namesAPerson(text) != want {
			t.Errorf("%q: got %v", text, !want)
		}
	}
}

func TestAWithheldTextNeedsItsSizeAndHash(t *testing.T) {
	for name, test := range map[string]struct {
		change func(text map[string]any)
		wrong  int
	}{
		"complete":         {func(map[string]any) {}, 0},
		"another sentence": {func(text map[string]any) { text["withheld"] = "no wish" }, 1},
		"an empty one":     {func(text map[string]any) { text["withheld"] = "" }, 1},
		"a file is named":  {func(text map[string]any) { text["file"] = "a.txt" }, 1},
		"no hash":          {func(text map[string]any) { delete(text, "sha256") }, 1},
		"a short hash":     {func(text map[string]any) { text["sha256"] = "abcd" }, 1},
		"no hex":           {func(text map[string]any) { text["sha256"] = strings.Repeat("xy", 32) }, 1},
		"no size":          {func(text map[string]any) { delete(text, "characters") }, 1},
		"a size of zero":   {func(text map[string]any) { text["characters"] = 0.0 }, 1},
		"neither":          {func(text map[string]any) { delete(text, "withheld") }, 1},
	} {
		text := map[string]any{"characters": 12.0, "sha256": strings.Repeat("ab", 32), "withheld": holdsAnAddress}
		test.change(text)
		a := &auditor{root: t.TempDir(), report: newReport("withheld"), named: map[string]bool{}}
		read := a.publishedText(node{value: text, seen: map[string]bool{}})
		if len(a.report.Differences) != test.wrong {
			t.Errorf("%s: %q", name, a.report.Differences)
		}
		if name == "complete" && !read.withheld {
			t.Error("a withheld text was read")
		}
	}
	for _, metric := range []string{"tokens", hostCutMetric, previewMetric, "bytes"} {
		if _, reason := (&auditor{}).measure(metricSpec{Name: metric}, published{withheld: true, cut: true}); reason != textWithheld {
			t.Errorf("%s: %q", metric, reason)
		}
	}
}
