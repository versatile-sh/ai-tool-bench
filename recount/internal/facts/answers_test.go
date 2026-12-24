package facts

import (
	"slices"
	"testing"
)

func TestTheExampleOfTheMethod(t *testing.T) {
	answers := []Answer{{"file": {"a.go"}, "line": {"2", "3"}}, {"file": {"b.go"}, "line": {"7"}}, {"file": {"c.go"}, "line": {"1"}}}
	for text, want := range map[string][]bool{
		"a.go:3: call()\nb.go:7: call()\nc.go:12: call()\n": {true, true, false},
		"c.go:1":          {false, false, true},
		"axgo:3 b.go:70":  {false, false, false},
		"a.go:2 and more": {true, false, false},
	} {
		var got []bool
		for _, answer := range answers {
			finder, err := NewFinder([]string{`{file}:{line}\b`}, answer)
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, finder.Shows(text))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}

func TestPatternsOfAnAnswer(t *testing.T) {
	answer := Answer{"file": {"a.go"}, "line": {"3"}}
	for name, test := range map[string]struct {
		patterns []string
		text     string
		count    int
		shown    bool
	}{
		"a missing part":            {[]string{`{name}`}, "a.go:3", 0, false},
		"one pattern is enough":     {[]string{`{file}#{line}$`, `src={file} loc=L{line}\b`}, "src=a.go loc=L3 x", 2, true},
		"the end of a line":         {[]string{`^{file}:{line}$`}, "x\na.go:3\ny", 1, true},
		"a count is not a mark":     {[]string{`{file}:\d{1}$`}, "a.go:3", 1, true},
		"another pattern still can": {[]string{`{name}`, `{file}`}, "a.go", 1, true},
	} {
		finder, err := NewFinder(test.patterns, answer)
		if err != nil || len(finder) != test.count || finder.Shows(test.text) != test.shown {
			t.Errorf("%s: %d patterns, shown %v, %v", name, len(finder), finder.Shows(test.text), err)
		}
	}
	if _, err := NewFinder([]string{"("}, answer); err == nil {
		t.Error("a broken pattern was accepted")
	}
}
