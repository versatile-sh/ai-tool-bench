package facts

import (
	"slices"
	"testing"
)

func TestWanted(t *testing.T) {
	for name, test := range map[string]struct {
		pattern, text string
		want          []Fact
	}{
		"several matches in one line":  {`"(\w+)"`, `"key": "value"`, []Fact{{Value: "key"}, {Value: "value"}}},
		"a repeated fact counts once":  {`^(\w+)$`, "one\ntwo\none", []Fact{{Value: "one"}, {Value: "two"}}},
		"the start is of each line":    {`^commit (\w+)`, "commit a1\n commit b2\ncommit c3", []Fact{{Value: "a1"}, {Value: "c3"}}},
		"a match stays in its line":    {`^[+]\s*(\S+)$`, "+\n+ next", []Fact{{Value: "next"}}},
		"a glued side is free":         {`^commit (\w{3})`, "commit abcdef", []Fact{{Value: "abc", FreeRight: true}}},
		"one glued match frees a side": {`"(\w{3})`, "\"app\"\n\"apps\"", []Fact{{Value: "app", FreeRight: true}}},
		"other text frees no side":     {`^(\w+)$`, "app\nmy_app is", []Fact{{Value: "app"}}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Wanted(test.pattern, test.text)
			if err != nil || !slices.Equal(got, test.want) {
				t.Errorf("got %+v (%v), want %+v", got, err, test.want)
			}
		})
	}
	for _, pattern := range []string{"(", "no group"} {
		if _, err := Wanted(pattern, "text"); err == nil {
			t.Errorf("the pattern %q was accepted", pattern)
		}
	}
}

func TestAnEndThatIsNoWordTouchesNothing(t *testing.T) {
	wanted, err := Wanted(`<p>([^<]+)`, "<p>part of the <a>")
	if err != nil {
		t.Fatal(err)
	}
	if got := Visible(wanted, "part of the library"); !got[0] {
		t.Error("the fact ends with a space, so the next word cannot be glued to it")
	}
	if got := Visible(wanted, "apart of the library"); got[0] {
		t.Error("the fact starts with a letter, so it must stand alone there")
	}
}

func TestVisible(t *testing.T) {
	for name, test := range map[string]struct {
		fact Fact
		text string
		want bool
	}{
		"alone":                          {Fact{Value: "a.py"}, "src: a.py and 2 more", true},
		"at both ends of the text":       {Fact{Value: "a.py"}, "a.py", true},
		"part of a longer name":          {Fact{Value: "a.py"}, "schema.py", false},
		"followed by a digit":            {Fact{Value: "x:1"}, "x:12", false},
		"next to an underscore":          {Fact{Value: "app"}, "_app", false},
		"next to a letter with accent":   {Fact{Value: "app"}, "éapp", false},
		"a later appearance is enough":   {Fact{Value: "a.py"}, "schema.py a.py", true},
		"overlapping appearances":        {Fact{Value: "a-a"}, "xa-a-a", true},
		"glued to a free side":           {Fact{Value: "abc", FreeRight: true}, "abcdef", true},
		"glued to the side not free":     {Fact{Value: "abc", FreeRight: true}, "xabc", false},
		"punctuation is not a neighbour": {Fact{Value: "a.py"}, "./a.py:3", true},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Visible([]Fact{test.fact}, test.text); got[0] != test.want {
				t.Errorf("got %v, want %v", got[0], test.want)
			}
		})
	}
}

func TestCount(t *testing.T) {
	if got := Count([]bool{true, false, true}); got != 2 {
		t.Errorf("got %d, want 2", got)
	}
}
