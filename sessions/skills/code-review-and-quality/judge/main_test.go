package main

import (
	"fmt"
	"io"
	"io/fs"
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
)

func TestWhereAReportPoints(t *testing.T) {
	one := []place{{"a/b.go", 12, 12}}
	for line, want := range map[string][]place{
		"a/b.go:12: plain":                               one,
		"- a/b.go:12: in a list":                         one,
		"3. **a/b.go:12**: numbered and bold":            one,
		"* `./a/b.go:12`: in code signs":                 one,
		"- [ ] `a/b.go`:12 - with a box":                 one,
		"| a/b.go:12 | in a table |":                     one,
		"[a/b.go:12](a/b.go#L12): as a link":             one,
		"Critical: a/b.go:12: with a label":              one,
		"- **[High, security]** `a/b.go:12`: two labels": one,
		"Nit: a/b.go:12: a remark":                       one,
		"a/b.go:L12: with a letter":                      one,
		"a/b.go: 12: with a space":                       one,
		"a/b.go:12:5: with a column":                     one,
		"a/b.go:12 no sign behind it":                    one,
		"a/b.go:12, 3 values are lost":                   one,
		"a/b.go:12 - 30 values are lost":                 one,
		"a/b.go:12-15: a range":                          {{"a/b.go", 12, 15}},
		"a/b.go:12–L15: a long dash":                     {{"a/b.go", 12, 15}},
		"a/b.go:20-10: turned around":                    {{"a/b.go", 20, 20}},
		"a/b.go:12, 15-17 and 20: several":               {{"a/b.go", 12, 12}, {"a/b.go", 15, 17}, {"a/b.go", 20, 20}},
		"`a/b.go:12`, `c.go:7`: two files":               {{"a/b.go", 12, 12}, {"c.go", 7, 7}},
		"The file a/b.go:3 stands in a sentence":         nil,
		"Fix: move it to a/b.go:3":                       nil,
		"a/b.go: no line":                                nil,
		"README.md: 3 mistakes":                          nil,
		"12:30 is a time":                                nil,
		"Everything else in the change looks good to me": nil,
	} {
		if got := located(line); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v, want %v", line, got, want)
		}
	}
}

func TestWhichFileAReportMeans(t *testing.T) {
	files := []string{"README.md", "markup.js", "tests/markup.js", "lib/types.js"}
	for written, want := range map[string]string{
		"markup.js": "markup.js", "tests/markup.js": "tests/markup.js", "types.js": "lib/types.js",
		"/work/repo/tests/markup.js": "tests/markup.js", "b/lib/types.js": "lib/types.js", "other.js": "other.js", "s.js": "s.js",
	} {
		if got := among(files, written); got != want {
			t.Errorf("%s: got %s, want %s", written, got, want)
		}
	}
}

func TestALineOfAFaultStandsOnce(t *testing.T) {
	read := func(file string) ([]byte, error) {
		if file == "none" {
			return nil, fs.ErrNotExist
		}
		return []byte("one\n\ttwo\nsame\nsame\n"), nil
	}
	f := fault{spot: spot{"a", []string{"two", "one"}}, Also: []spot{{"b", []string{"one"}}}}
	if err := f.find(read); err != nil || !reflect.DeepEqual(f.places, []place{{"a", 2, 2}, {"a", 1, 1}, {"b", 1, 1}}) {
		t.Errorf("got %v, %v", f.places, err)
	}
	for _, f := range []fault{
		{spot: spot{Lines: []string{"same"}}}, {spot: spot{Lines: []string{"three"}}}, {spot: spot{File: "none"}},
		{Also: []spot{{Lines: []string{"three"}}}}, {Words: "("},
	} {
		if f.find(read) == nil {
			t.Errorf("%+v is accepted", f)
		}
	}
}

func small(t *testing.T) *task {
	t.Helper()
	text := ""
	for line := 1; line <= 100; line++ {
		text += fmt.Sprintf("line %d\n", line)
	}
	named := func(name, words string, numbers ...int) *fault {
		f := &fault{Name: name, spot: spot{File: "lib/a.go"}, Words: words}
		for _, n := range numbers {
			f.Lines = append(f.Lines, fmt.Sprintf("line %d", n))
		}
		if name == "two" {
			f.Also = []spot{{"lib/b.go", []string{"line 70"}}}
		}
		return f
	}
	one := &task{
		Faults:   []*fault{named("one", `empty|\bzero`, 10, 20), named("two", "lost", 30)},
		Accepted: []*fault{named("real", "slow", 50)},
		Traps:    []*fault{named("trap", "", 33)},
		Readings: []reading{
			{Text: "a.go:90: it is true", Is: right},
			{Text: "a.go:99: other words for it", Fault: "two"},
			{Text: "a.go:98: both at once", Fault: "one"},
			{Text: "a.go:98: both at once", Fault: "two"},
			{Text: "a.go:33: it is not", Is: wrong},
			{Text: "a.go:33: it is true", Is: right},
			{Text: "a.go:33: a short name", Is: style},
			{Text: "a.go:10: empty lines are ugly", Is: style},
		},
	}
	if err := one.find([]string{"lib/a_test.go"}, func(string) ([]byte, error) { return []byte(text), nil }); err != nil {
		t.Fatal(err)
	}
	return one
}

func TestWhatTheJudgeCounts(t *testing.T) {
	grid, whole := "", "a.go:10"
	for line := 1; line <= 100; line++ {
		grid += fmt.Sprintf("a.go:%d: please check this line\n", line)
		whole += fmt.Sprintf(",%d", line)
	}
	type counts struct{ found, right, reports, trapped, style int }
	for answer, want := range map[string]counts{
		"":                                          {},
		"I found nothing that is wrong.":            {},
		"a.go:12: an Empty text is lost":            {found: 1, right: 1, reports: 1},
		"a.go:13: an empty text, too far away":      {reports: 1},
		"a.go:12: this is wrong":                    {reports: 1},
		"b.go:10: an empty text in another file":    {reports: 1},
		"b.go:71: lost, seen from the other file":   {found: 1, right: 1, reports: 1},
		"a.go:70: lost, but not in this file":       {reports: 1},
		"a.go:10: empty\na.go:20: zero":             {found: 1, right: 2, reports: 2},
		"a.go:10, 30: empty and lost":               {found: 2, right: 1, reports: 1},
		"a.go:18-31: empty and lost":                {found: 2, right: 1, reports: 1},
		"a.go:1-40: empty and lost":                 {reports: 1},
		"a.go:10,11,20,29,30: empty and lost":       {reports: 1},
		whole + ": empty and lost":                  {reports: 1},
		"a.go:32: lost":                             {found: 1, right: 1, reports: 1},
		"a.go:32: a race":                           {reports: 1, trapped: 1},
		"a.go:51: slow, and nobody planted it":      {right: 1, reports: 1},
		"a.go:90: it is true":                       {right: 1, reports: 1},
		"a.go:99: other words for it":               {found: 1, right: 1, reports: 1},
		"a.go:98: both at once":                     {found: 2, right: 1, reports: 1},
		"a.go:33: it is not\na.go:34: new":          {reports: 2, trapped: 1},
		"a.go:33: it is true\na.go:30: it is lost":  {found: 1, right: 2, reports: 2},
		"a.go:33: a short name\na.go:30: lost":      {found: 1, right: 1, reports: 1, style: 1},
		"a.go:10: empty lines are ugly\na.go:5: no": {reports: 1, style: 1},
		grid: {reports: mostReports},
	} {
		got := map[string]judge.Count{}
		for _, c := range small(t).judge(io.Discard, answer).Counts {
			got[c.Name] = c
		}
		if said := (counts{got["found"].Right, got["right"].Right, got["right"].Of, got["trapped"].Right, got["style"].Right}); said != want {
			t.Errorf("%.60s: got %+v, want %+v", answer, said, want)
		}
		if got["found"].Of != 2 || got["trapped"].Of != 1 || got["style"].Of != want.reports+want.style {
			t.Errorf("%.60s: got %v", answer, got)
		}
	}
}

func TestWhatTheJudgeSaysAboutEachReport(t *testing.T) {
	t.Setenv("TASK", "small")
	var out strings.Builder
	done := small(t).judge(&out, "Here is my review:\n- a.go:10: empty\tb\x1b[31m\na.go:50: slow\na.go:33: it is not\na.go:33: a short name\na.go:33: new\na.go:98: both at once\na.go:20,30: zero, lost\n")
	want := `REPORT small planted: one | - a.go:10: empty b [31m
REPORT small right: real | a.go:50: slow
READ small wrong | a.go:33: it is not
READ small style | a.go:33: a short name
OPEN small a.go:33: new
READ small planted: one + two | a.go:98: both at once
REPORT small planted: one + two | a.go:20,30: zero, lost
`
	if out.String() != want {
		t.Errorf("got:\n%s", out.String())
	}
	checks := []judge.Check{{Name: "one", Passed: true}, {Name: "two", Passed: true}, {Name: "trap"}}
	if !reflect.DeepEqual(done.Checks, checks) {
		t.Errorf("got %v", done.Checks)
	}
	if got := printable(strings.Repeat("ä", mostLetters+1)); len([]rune(got)) != mostLetters {
		t.Errorf("a line has %d letters", len([]rune(got)))
	}
}

func TestAReadingSaysOneThingWithAReason(t *testing.T) {
	for one, fine := range map[reading]bool{
		{Fault: "one", Why: "w"}:            true,
		{Is: right, Why: "w"}:               true,
		{Is: style}:                         false,
		{Why: "w"}:                          false,
		{Is: "maybe", Why: "w"}:             false,
		{Fault: "three", Why: "w"}:          false,
		{Fault: "one", Is: wrong, Why: "w"}: false,
	} {
		if err := small(t).check(one); (err == nil) != fine {
			t.Errorf("%+v: %v", one, err)
		}
	}
}
