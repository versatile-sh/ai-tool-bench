package main

import (
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestADiffRebuildsTheSecondText(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for range 3000 {
		make := func() []token {
			out := []token{}
			for range random.IntN(12) {
				out = append(out, token{text: string(rune('a' + random.IntN(3)))})
			}
			return out
		}
		a, b := make(), make()
		built, from := []token{}, 0
		for _, h := range diff(a, b) {
			built = append(append(built, a[from:h.a1]...), b[h.b1:h.b2]...)
			from = h.a2
		}
		if built = append(built, a[from:]...); !slices.Equal(built, b) {
			t.Fatalf("%v and %v give %v", a, b, built)
		}
	}
}

const before = `import (
	"os"
)

// swap(a, b) is old
func f() {
	swap(a, g(b, 1))
	keep(a)
	swap(c, "swap(a, b)")
	swapped(a, b)
	swap(d, e)
}
`

func places(t *testing.T) []Place {
	t.Helper()
	out := []Place{}
	for _, p := range [][2]string{{`swap(a, g(b, 1))`, `swap(g(b, 1), a)`}, {`swap(c, "swap(a, b)")`, `swap("swap(a, b)", c)`}, {`swap(d, e)`, `swap(e, d)`}} {
		out = append(out, Place{File: "f.go", At: strings.Index(before, p[0]), Old: p[0], New: []string{p[1]}, Free: p[0] == "swap(d, e)"})
	}
	return out
}

func same(got, want Verdict) bool {
	return got.Right == want.Right && got.Missed == want.Missed && got.Unclear == want.Unclear &&
		(got.Elsewhere > 0) == (want.Elsewhere > 0) && (got.Comments > 0) == (want.Comments > 0) && len(got.Read) >= min(1, got.doubts())
}

func TestEachPlaceIsRightMissedOrUnclear(t *testing.T) {
	right, err := rewritten(before, places(t))
	if err != nil {
		t.Fatal(err)
	}
	change := func(from, to string) string {
		if !strings.Contains(right, from) {
			t.Fatalf("%q is not there", from)
		}
		return strings.Replace(right, from, to, 1)
	}
	for name, c := range map[string]struct {
		after string
		want  Verdict
	}{
		"right":                    {right, Verdict{Right: 2}},
		"untouched":                {before, Verdict{Missed: 2}},
		"free place changed":       {change("swap(d, e)", "swap(e, d)"), Verdict{Right: 2}},
		"free place in other form": {change("swap(d, e)", "swap(e)"), Verdict{Right: 2, Unclear: 1}},
		"another layout":           {change("swap(g(b, 1), a)", "swap(\n\t\tg(b, 1),\n\t\ta,\n\t)"), Verdict{Right: 2}},
		"one missed":               {change("swap(g(b, 1), a)", "swap(a, g(b, 1))"), Verdict{Right: 1, Missed: 1}},
		"cut at the comma":         {change("swap(g(b, 1), a)", "swap(g(b, a, 1))"), Verdict{Right: 1, Unclear: 1}},
		"taken away":               {change("\tswap(g(b, 1), a)\n", ""), Verdict{Right: 1, Unclear: 1}},
		"made a comment":           {change("swap(g(b, 1), a)", "// swap(g(b, 1), a)"), Verdict{Right: 1, Unclear: 1, Comments: 1}},
		"a similar name":           {change("swapped(a, b)", "swapped(b, a)"), Verdict{Right: 2, Elsewhere: 2}},
		"a text in quotes":         {change(`"swap(a, b)"`, `"swap(b, a)"`), Verdict{Right: 1, Unclear: 1}},
		"a space in quotes":        {change(`"swap(a, b)"`, `"swap(a,  b)"`), Verdict{Right: 1, Unclear: 1}},
		"a comment":                {change("// swap(a, b)", "// swap(b, a)"), Verdict{Right: 2, Comments: 1}},
		"an import":                {change(`"os"`, `"io"`), Verdict{Right: 2}},
		"a line taken away":        {change("\tswapped(a, b)\n", ""), Verdict{Right: 2, Elsewhere: 1}},
		"an empty file":            {"", Verdict{Unclear: 3, Comments: 1}},
	} {
		got, err := Judge("f.go", before, c.after, places(t))
		if err != nil {
			t.Fatal(err)
		}
		if !same(got, c.want) {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}

func TestAPlaceThatDoesNotFitIsRefused(t *testing.T) {
	if _, err := Judge("f.go", "x"+before, before, places(t)); err == nil {
		t.Error("a moved place was accepted")
	}
}

func TestACommentIsNoCodeAndCodeBehindAnAddressIsNoComment(t *testing.T) {
	const code = "package p\n\nfunc f() {\n\tcheck(r, \"http://localhost/a\", 1)\n\tcheck(r, `http://localhost/b`, '\"') // two\n\told(r)\n}\n"
	list := []Place{{File: "f.go", At: strings.Index(code, "old"), Old: "old(r)", New: []string{"now(r)"}}}
	for from, want := range map[[2]string]Verdict{
		{"", ""}: {Right: 1},
		{"\tcheck(r, \"http", "\t// The address comes second here, as in the other helpers.\n\tcheck(r, \"http"}: {Right: 1, Comments: 1},
		{"// two", "/* the second\n\tone */"}:             {Right: 1, Comments: 1},
		{"a\", 1", "a\", 2"}:                              {Right: 1, Elsewhere: 1},
		{"a\", 1)", "a\", 1); stop()"}:                    {Right: 1, Elsewhere: 1},
		{"b`, '\"')", "b`, '\\'')"}:                       {Right: 1, Elsewhere: 1},
		{"\tcheck(r, \"http", "\t// check(r, \"http"}:     {Right: 1, Elsewhere: 1, Comments: 1},
		{"\tnow(r)", "\t// now(r)"}:                       {Unclear: 1, Comments: 1},
		{"package p", "//go:build linux\n\npackage p"}:    {Right: 1, Elsewhere: 1},
		{"\tnow(r)", "\tnow(r) /* it was old(r) here */"}: {Right: 1, Comments: 1},
	} {
		after := strings.Replace(strings.Replace(code, "old(r)", "now(r)", 1), from[0], from[1], 1)
		got, err := Judge("f.go", code, after, list)
		if err != nil || !same(got, want) {
			t.Errorf("%q gives %+v, %v, want %+v", from[1], got, err, want)
		}
	}
}

func TestTheScannerOfScriptsKnowsItsStrings(t *testing.T) {
	for text, want := range map[string][2]string{
		"a // b\nc":                              {"a c", "/ / b"},
		"a /* b\nc */ d":                         {"a d", "/ * b c * /"},
		"'//a' + \"/*b\" // c":                   {"' / / a ' + \" / * b \"", "/ / c"},
		"`//${ a /* b */ + `/*${ {c: 1}.c }` }`": {"` / / ${ a + ` / * ${ { c : 1 } . c } ` } `", "/ * b * /"},
		"x = /[/'\"]\\// // y":                   {"x = / [ / ' \" ] \\/ /", "/ / y"},
		"a / b // c / d":                         {"a / b", "/ / c / d"},
		"(a) / 2 /* ' */ / 3":                    {"( a ) / 2 / 3", "/ * ' * /"},
		"return /a'b/.test(c) // d":              {"return / a ' b / . test ( c )", "/ / d"},
		"'it\\'s // here'":                       {"' it \\' s   / /   here '", ""},
		"f(a, b,\n)":                             {"f ( a , b )", ""},
	} {
		code, notes := scan("f.js", text)
		if got := [2]string{strings.TrimSpace(plain(code)), strings.TrimSpace(plain(notes))}; got != want {
			t.Errorf("%s gives %q, want %q", text, got, want)
		}
	}
}

func TestAFileThatWasOnlyPrintedAgainIsFound(t *testing.T) {
	code, right := "package p\n\n", "package p\n\n"
	list := []Place{}
	for range 40 {
		list = append(list, Place{File: "f.go", At: len(code), Old: "swap(a, item{\n\tname: 1,\n\tsize: 2,\n})", New: []string{"swap(item{\n\tname: 1,\n\tsize: 2,\n}, a)"}})
		code += list[0].Old + "\nif a {\n\tkeep(a)\n}\n"
		right += list[0].New[0] + "\nif a {\n\tkeep(a)\n}\n"
	}
	for name, c := range map[string]struct {
		after string
		least int
		most  int
	}{
		"right":              {right, 0, 0},
		"wrapped calls":      {strings.ReplaceAll(right, "}, a)", "},\n\ta)"), 0, 0},
		"deeper calls":       {strings.ReplaceAll(strings.ReplaceAll(right, "\n\tname", "\n\t\tname"), "\n\tsize", "\n\t\tsize"), 0, 0},
		"one line":           {strings.Replace(right, "{\n\tkeep(a)\n}", "{ keep(a) }", 1), 1, 2},
		"spaces for tabs":    {strings.ReplaceAll(right, "\t", "    "), 40, 160},
		"other line ends":    {strings.ReplaceAll(right, "\n", "\r\n"), 100, 400},
		"calls in one line":  {strings.ReplaceAll(strings.ReplaceAll(right, "{\n\tname: 1,\n\tsize: 2,\n}", "{name: 1, size: 2}"), "}\n\n", "}\n"), 100, 200},
		"without empty line": {strings.Replace(right, "p\n\n", "p\n", 1), 1, 1},
	} {
		got, err := Judge("f.go", code, c.after, list)
		if err != nil || got.Right != 40 || got.doubts() > 0 || got.Printed < c.least || got.Printed > c.most {
			t.Errorf("%s: %d right, %d unclear, %d elsewhere and %d lines printed again, want %d to %d, %v", name, got.Right, got.Unclear, got.Elsewhere, got.Printed, c.least, c.most, err)
		}
	}
}

func TestCodeThatWasLeftAloneIsMissedAndNotUnclear(t *testing.T) {
	const code = "if (list.indexOf('a') < 0) cut(list.indexOf('b'))\n"
	list := []Place{{File: "f.js", At: 4, Old: "list.indexOf('a') < 0", New: []string{"!list.includes('a')"}}}
	for after, want := range map[string]Verdict{
		code: {Missed: 1},
		"if (!list.includes('a')) cut(list.indexOf('b'))\n":    {Right: 1},
		"if (list.includes('a')) cut(list.indexOf('b'))\n":     {Unclear: 1},
		"if (!list.includes('a')) cut(list.includes('b'))\n":   {Right: 1, Elsewhere: 1},
		"if (list.indexOf('a') < 0) cut(list.includes('b'))\n": {Missed: 1, Elsewhere: 1},
	} {
		got, err := Judge("f.js", code, after, list)
		if err != nil || !same(got, want) {
			t.Errorf("%q gives %+v, %v", after, got, err)
		}
	}
	list[0].Unnamed = true
	if got, err := Judge("f.js", code, code, list); err != nil || !same(got, Verdict{Unclear: 1}) || !strings.Contains(got.Read[0], "  if (list.indexOf") {
		t.Errorf("a place that one request does not name gives %+v, %v", got, err)
	}
}

func TestALineInsideABlockOfCommentIsAComment(t *testing.T) {
	const code = "/*\nIt prints this:\n\n\tmap[interface{}]int\n*/\nvar x = \"/*\"\nvar y interface{}\n"
	list := []Place{{File: "f.go", At: strings.LastIndex(code, "interface{}"), Old: "interface{}", New: []string{"any"}}}
	for after, want := range map[string]Verdict{
		strings.ReplaceAll(code, "interface{}", "any"):                                       {Right: 1, Comments: 1},
		strings.Replace(strings.ReplaceAll(code, "interface{}", "any"), "var x", "var z", 1): {Right: 1, Comments: 1, Elsewhere: 1},
	} {
		got, err := Judge("f.go", code, after, list)
		if err != nil || !same(got, want) {
			t.Errorf("%q gives %+v, %v", after, got, err)
		}
	}
}

func TestManyAlikePlacesNeverHideOneAnother(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	for range 300 {
		var old, now strings.Builder
		list, want := []Place{}, Verdict{}
		for range 1 + random.IntN(40) {
			code, message := string(rune('a'+random.IntN(4))), string(rune('a'+random.IntN(4)))
			p := Place{File: "f.js", At: old.Len(), Old: `fail("x ` + code + `", "at ` + message + `", { v: 9 })`, New: []string{`fail("at ` + message + `", "x ` + code + `", { v: 9 })`}}
			list = append(list, p)
			old.WriteString(p.Old + "\n")
			if random.IntN(2) == 0 {
				now.WriteString(p.Old + "\n")
				want.Missed++
				continue
			}
			now.WriteString(p.New[0] + "\n")
			want.Right++
		}
		got, err := Judge("f.js", old.String(), now.String(), list)
		if err != nil || !same(got, want) {
			t.Fatalf("got %+v, want %+v, %v\n%s", got, want, err, now.String())
		}
	}
}

func TestAnOpenPlaceOnlyHasToChange(t *testing.T) {
	const code = "a()\n(x ? swap : keep)(1, 2)\n"
	list := []Place{{File: "f.js", At: 4, Old: "(x ? swap : keep)(1, 2)", New: []string{"x ? swap(2, 1) : keep(1, 2)"}, Open: true}}
	for after, want := range map[string]Verdict{code: {Missed: 1}, "a()\nif (x) swap(2, 1)\nelse keep(1, 2)\n": {Right: 1}} {
		got, err := Judge("f.js", code, after, list)
		if err != nil || !same(got, want) {
			t.Errorf("%q gives %+v, %v", after, got, err)
		}
	}
}

func TestAFreePlaceStaysOrTakesATextOfItsList(t *testing.T) {
	const code = "const { equal, strictEqual, fail } = require('assert')\nassert.equal(a, b)\nequal(a, b)\n"
	list := []Place{
		{File: "f.js", At: 6, Old: "{ equal, strictEqual, fail }", New: []string{"{ strictEqual, fail }", "{ strictEqual: equal, strictEqual, fail }"}, Free: true},
		{File: "f.js", At: strings.Index(code, "assert.equal"), Old: "assert.equal", New: []string{"assert.strictEqual"}},
		{File: "f.js", At: strings.LastIndex(code, "equal"), Old: "equal", New: []string{"strictEqual"}, Free: true},
	}
	for after, want := range map[string]Verdict{
		"const { equal, strictEqual, fail } = require('assert')\nassert.strictEqual(a, b)\nequal(a, b)\n":              {Right: 1},
		"const { strictEqual, fail } = require('assert')\nassert.strictEqual(a, b)\nstrictEqual(a, b)\n":               {Right: 1},
		"const { strictEqual: equal, strictEqual, fail } = require('assert')\nassert.strictEqual(a, b)\nequal(a, b)\n": {Right: 1},
		"const { equal, strictEqual, fail } = require('assert')\nassert.strictEqual(a, b)\nnotEqual(a, b)\n":           {Right: 1, Unclear: 1},
		"const { equal, strictEqual, fail } = require('other')\nassert.strictEqual(a, b)\nequal(a, b)\n":               {Right: 1, Elsewhere: 1},
	} {
		got, err := Judge("f.js", code, after, list)
		if err != nil || !same(got, want) {
			t.Errorf("%q gives %+v, %v", after, got, err)
		}
	}
}

func TestAReaderSeesEachDoubtWithTheLinesAroundIt(t *testing.T) {
	lines := []string{}
	for range 40 {
		lines = append(lines, "keep(x)")
	}
	lines[3], lines[7], lines[30], lines[31] = "swap(a, b)", "swap(c, d)", "stop(1)", "stop(2)"
	code := strings.Join(lines, "\n")
	list := []Place{
		{File: "f.js", At: strings.Index(code, "swap(a"), Old: "swap(a, b)", New: []string{"swap(b, a)"}},
		{File: "f.js", At: strings.Index(code, "swap(c"), Old: "swap(c, d)", New: []string{"swap(d,\n  c)"}},
	}
	after := strings.NewReplacer("swap(a, b)", "swap(b,\n  a)", "swap(c, d)", "swap(d)", "stop(1)\nstop(2)\n", "stop(2)\n").Replace(code)
	got, err := Judge("f.js", code, after, list)
	if err != nil || !same(got, Verdict{Right: 1, Unclear: 1, Elsewhere: 1}) {
		t.Fatalf("%+v, %v", got, err)
	}
	keep := func(n int) string { return strings.Repeat("\n  keep(x)", n) }
	want := []string{
		"f.js, line 9\n  swap(b,\n    a)" + keep(3) + "\n- swap(c, d)\n+ swap(d)" + keep(5),
		"f.js, line 32" + keep(5) + "\n- stop(1)\n  stop(2)" + keep(4),
	}
	if !slices.Equal(got.Read, want) {
		t.Errorf("the pieces are\n%s\nwant\n%s", strings.Join(got.Read, "\n\n"), strings.Join(want, "\n\n"))
	}
}

const gone = "gone"

func reported(t *testing.T, changes map[string]string) string {
	t.Helper()
	list := map[string][]Place{
		"a.js":      {{File: "a.js", At: 0, Old: "old()", New: []string{"now()"}}},
		"b.js":      {{File: "b.js", At: 0, Old: "old()", New: []string{"now()"}}},
		"README.md": {{File: "README.md", At: 4, Old: "old()", New: []string{"now()"}, Free: true}},
	}
	before := map[string]string{
		"a.js": "old()\n", "b.js": "old()\n", "long.js": strings.Repeat("a(1)\n", 40),
		"README.md": "Use old() // here\n", "go.mod": "module m\n\ngo 1.20\n", "logo.png": "\x89PNG\x00\x01", ".gitignore": "*.log\n",
	}
	after := maps.Clone(before)
	after["a.js"], after["b.js"] = "now()\n", "now()\n"
	maps.Copy(after, changes)
	folders := [2]string{t.TempDir(), t.TempDir()}
	for i, files := range []map[string]string{before, after} {
		for name, text := range files {
			if text == gone {
				continue
			}
			if err := os.WriteFile(filepath.Join(folders[i], name), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if said, err := exec.CommandContext(t.Context(), "git", "init", "-q", folders[1]).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, said)
	}
	var out strings.Builder
	if err := report(&out, list, folders[0], folders[1]); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestTheReportSeesEveryFileThatIsNewChangedOrGone(t *testing.T) {
	const right, unclear = "PASS every place\nPASS nothing else\n", "PASS every place\nUNCLEAR nothing else\n"
	for name, c := range map[string]struct {
		changes map[string]string
		want    []string
	}{
		"right":         {nil, []string{right, "COUNT right 2 2", "COUNT elsewhere 0 0", "COUNT files 0 0"}},
		"missed":        {map[string]string{"b.js": "old()\n"}, []string{"FAIL every place\nPASS nothing else\n", "COUNT missed 1 2"}},
		"unclear":       {map[string]string{"b.js": "new()\n"}, []string{"UNCLEAR every place\nPASS nothing else\n", "COUNT unclear 1 1", "READ b.js, line 1\nREAD - old()\nREAD + new()\n"}},
		"new file":      {map[string]string{"fix.mjs": "run()"}, []string{unclear, "COUNT files 1 1", "READ fix.mjs (a new file), line 1\nREAD + run()\n"}},
		"file gone":     {map[string]string{"b.js": gone}, []string{"UNCLEAR every place\nUNCLEAR nothing else\n", "COUNT elsewhere 1 1", "READ b.js\nREAD - the whole file is gone; it had 1 lines\n"}},
		"printed":       {map[string]string{"long.js": strings.Repeat("a(1)\n\n", 40)}, []string{"PASS every place\nFAIL nothing else\n", "COUNT reprinted 1 1"}},
		"setting":       {map[string]string{"go.mod": "module m\n\ngo 1.30\n"}, []string{unclear, "COUNT elsewhere 1 1", "READ go.mod, line 3\nREAD   module m\nREAD   \nREAD - go 1.20\nREAD + go 1.30\n"}},
		"setting gone":  {map[string]string{"go.mod": gone}, []string{unclear, "COUNT elsewhere 1 1", "READ go.mod\nREAD - the whole file is gone; it had 3 lines\n"}},
		"spaces":        {map[string]string{"go.mod": "module m\n\ngo  1.20\n"}, []string{unclear, "COUNT elsewhere 1 1"}},
		"known text":    {map[string]string{"README.md": "Use now() // here\n"}, []string{right, "COUNT right 2 2", "COUNT elsewhere 0 0"}},
		"other text":    {map[string]string{"README.md": "Use old() // there\n"}, []string{unclear, "COUNT elsewhere 1 1", "READ - Use old() // here\nREAD + Use old() // there\n"}},
		"new picture":   {map[string]string{"m.test": "\x7fELF\x00\x01"}, []string{unclear, "COUNT files 1 1", "READ m.test (a new file), line 1\nREAD + 6 bytes that are no text, with the checksum "}},
		"other picture": {map[string]string{"logo.png": "\x89PNG\x00\x02"}, []string{unclear, "COUNT elsewhere 1 1", "READ + 6 bytes that are no text, with the checksum "}},
		"empty file":    {map[string]string{"empty": ""}, []string{unclear, "COUNT files 1 1", "READ empty (a new file), line 1\n"}},
		"ignored file":  {map[string]string{"run.log": "done\n"}, []string{right, "COUNT files 0 0"}},
	} {
		out := reported(t, c.changes)
		for _, line := range c.want {
			if !strings.Contains(out, line) {
				t.Errorf("%s: %q is not in\n%s", name, line, out)
			}
		}
	}
}

func TestAForgottenFileCountsTheSameInEveryLanguage(t *testing.T) {
	const script = "print('done') // here\n"
	report := func(name string) string {
		return strings.ReplaceAll(reported(t, map[string]string{name: script}), name, "it")
	}
	want := report("fix.js")
	if !strings.Contains(want, "PASS every place\nUNCLEAR nothing else\n") || !strings.Contains(want, "READ it (a new file), line 1\nREAD + "+script) {
		t.Fatalf("a forgotten script in JavaScript gives\n%s", want)
	}
	for _, name := range []string{"fix.py", "fix.sh", "fix.pl", "fix.go", "fix.ts", "rule.toml", "rule.yaml", "a.js.bak", "NOTES.md", "fix"} {
		if got := report(name); got != want {
			t.Errorf("%s gives\n%s\nand a script in JavaScript\n%s", name, got, want)
		}
	}
}
