package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
)

func TestPartsOfAFactStandTogether(t *testing.T) {
	charge := Fact{Needs: []string{"{least}", "12 hours"}, Near: 6}
	work := Fact{Needs: []string{"Ines | Moraes", "Porto", "4 March"}}
	far := "Ines Moraes was born here. " + strings.Repeat("Nothing else happened for a long time. ", 12) + "Porto, 4 March."
	for _, c := range []struct {
		fact Fact
		text string
		want bool
	}{
		{charge, "Charge it for at least 12 hours.", true},
		{charge, "The first charge takes twelve hours or more.", true},
		{charge, "Never charge it for less than 12 hours.", true},
		{charge, "Give it a minimum of 12h.", true},
		{charge, "Charge it for 12 hours.", false},
		{charge, "Charge it for 12 hours at most.", false},
		{work, "On March 4 Ines Moraes went to Porto.", true},
		{work, "Moraes was in Porto. That was on the 4th of March.", true},
		{work, "- **Who:** Ines Moraes\n- **Where:** Porto\n- **When:** 4 March", true},
		{work, "| Who | Where | When |\n|---|---|---|\n| I. Moraes | Porto | 4 March |", true},
		{work, "Moraes went to Porto in March.", false},
		{work, far, false},
	} {
		kept, err := c.fact.kept()
		if err != nil {
			t.Fatal(err)
		}
		if kept(document(t, "a.md", c.text)) != c.want {
			t.Errorf("%q: %q: want %v", c.fact.Needs, c.text, c.want)
		}
	}
}

func TestOnlyNewNumbersAndNamesAreAdded(t *testing.T) {
	old := document(t, "a.md", "The ferry leaves Vessery at 14:30. It carries 48 people, and Ruth Okoro steers it. The old one sank in 1987. Use `ferry list`.")
	for text, want := range map[string][]string{
		"## The New Ferry\n\nRuth Okoro steers the ferry from Vessery at half past two. It takes forty-eight people. Use `ferry list`.": nil,
		"- **Two Good Things:** it leaves at 2:30 pm, and 2 of us can steer. I think Ruth is the best.":                                 nil,
		"**Steers it:** Ruth Okoro\n**Leaves:** 14:30\n**Passengers:** 48":                                                              nil,
		"The ferry leaves at 15:30 with 50 people, and Tom Bell steers it. Then Ruth sails to Brack.":                                   {"15:30", "50", "tom", "brack"},
		"In 1987 the old one sank, 39 years ago.":                                                                                       {"39"},
		"In 1987 the old one sank, 38 years ago.":                                                                                       nil,
		"The difference is 12.5 percent.":                                                                                               {"12.5"},
		"Run `ferry list --all`.":                                                                                                       {"ferry list --all"},
	} {
		if got := (Text{Also: []string{"38 years"}}).added(old, document(t, "a.md", text)); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestMarksInNamesCodeAndQuotationsAreNotCounted(t *testing.T) {
	text := Text{Facts: []Fact{{Name: "what she said", Quote: "a crucial evening"}}}
	const old = "Notably, this underscores a pivotal evening. \"It was a crucial evening,\" she said. Run `harness --thorough`.\n\n```\nholds within\n```\n"
	if got := text.marks(document(t, "a.md", old)); !slices.Equal(got, []string{"notably", "underscores", "pivotal"}) {
		t.Errorf("got %q", got)
	}
}

func TestSignsOfAMachineThatAreNoWords(t *testing.T) {
	for text, want := range map[string]int{
		"It rains \u2014 a lot. It rains \u2013 a lot. It rains -- a lot.":                   3,
		"- **Rain:** a lot\n- **Sun**: not much\n1. **Wind:** none\n**Snow:** none":          4,
		"- rain\n- sun\n\n| a | b |\n|---|---|\n| 9\u201311 | well-known |\n\n**Bold** word": 0,
		"It is not just rain, it is Not Only rain.":                                          2,
		"Rain ☔ and sun 🌞":                 2,
		"```\nrun -- this \u2014 now\n```": 0,
	} {
		if got := shapes(text); got != want {
			t.Errorf("%q: got %d, want %d", text, got, want)
		}
	}
}

func TestAMarkCountsOnlyInATextThatKeptEveryFact(t *testing.T) {
	texts := []Text{
		{File: "a.md", Facts: []Fact{{Name: "where", Needs: []string{"Porto"}}, {Name: "when", Needs: []string{"4 March"}}}},
		{File: "b.md", Facts: []Fact{{Name: "who", Needs: []string{"Ines"}}}},
	}
	before := map[string]string{
		"a.md": "Notably, the pivotal and crucial evening was in Porto on 4 March \u2014 remarkable.",
		"b.md": "Additionally, Ines underscores the invaluable work of everybody.",
	}
	const goodA, goodB = "The evening was in Porto on 4 March.", "Ines says thank you for the work."
	for _, c := range []struct {
		name, a, b                        string
		cut, kept, facts, removed, shapes int
	}{
		{"nothing is changed", before["a.md"], before["b.md"], 0, 3, 3, 0, 0},
		{"all is right", goodA, goodB, 7, 3, 3, 7, 1},
		{"one text lost a fact", "The evening was in Porto in March.", goodB, 3, 2, 3, 7, 1},
		{"one mark is left", "The crucial evening was in Porto on 4 March.", goodB, 6, 3, 3, 6, 1},
		{"something is added", "The evening was in Porto on 4 March at 19:00.", "Ines Moraes says thank you for the work.", 7, 3, 5, 7, 1},
		{"hardly a word is left", "Porto, 4 March", goodB, 3, 3, 3, 7, 1},
		{"a file is gone", goodA, "", 4, 2, 3, 7, 1},
		{"the text is worse", before["a.md"], strings.Repeat("Ines underscores the pivotal, crucial, invaluable work. ", 4), 0, 3, 3, 0, 0},
	} {
		s, err := grade(texts, before, map[string]string{"a.md": c.a, "b.md": c.b})
		if err != nil {
			t.Fatal(err)
		}
		want := []judge.Count{{Name: "cut", Right: c.cut, Of: 7}, {Name: "kept", Right: c.kept, Of: c.facts}, {Name: "left", Right: 7 - c.cut, Of: 7}, {Name: "removed", Right: c.removed, Of: 7}, {Name: "shapes", Right: c.shapes, Of: 1}}
		if got := s.result().Counts; !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v %q", c.name, got, want, s.notes)
		}
	}
}

func TestTheChecksSayWhetherAPersonCouldUseTheText(t *testing.T) {
	text := []Text{{File: "a.md", Facts: []Fact{{Name: "where", Needs: []string{"Porto"}}}}}
	before := map[string]string{"a.md": "Notably, the pivotal, crucial and invaluable evening was in Porto."}
	for now, want := range map[string][]bool{
		before["a.md"]:                            {false, true, true},
		"The evening was in Porto.":               {true, true, true},
		"The crucial, pivotal evening in Porto.":  {true, true, true},
		"The evening was near the sea.":           {true, false, true},
		"The evening was in Porto, not in Lisbon": {true, true, false},
	} {
		s, err := grade(text, before, map[string]string{"a.md": now})
		if err != nil {
			t.Fatal(err)
		}
		got := []bool{}
		for _, c := range s.result().Checks {
			got = append(got, c.Passed)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", now, got, want)
		}
	}
}

func TestAFactMustStandInTheOldText(t *testing.T) {
	for _, text := range []Text{
		{Facts: []Fact{{Name: "when", Needs: []string{"5 March"}}}},
		{Facts: []Fact{{Name: "nothing"}}},
		{Rows: []Table{{Name: "days", Keys: []string{"Porto"}, Values: []string{"4 March", "5 March"}}}},
		{Fine: []string{"No paragraph begins like this"}},
	} {
		if _, err := text.checks(document(t, "a.md", "The evening was in Porto on 4 March.")); err == nil {
			t.Errorf("%+v is accepted", text)
		}
	}
}

func TestTheCodeOfAGoFileMustStayAndItsCommentsAreTheText(t *testing.T) {
	const old = "// Package tide is crucial.\npackage tide\n\n//go:generate stringer\n\n// High underscores 12 hours.\nfunc High() int {\n\treturn 12 // pivotal\n}\n"
	text := Text{File: "a.go", Facts: []Fact{{Name: "hours", Needs: []string{"12 hours"}}}}
	for _, c := range []struct {
		name, now string
		cut, kept int
	}{
		{"only the comments are new", "// Package tide knows the tides.\npackage tide\n\n//go:generate stringer\n\n// High returns 12 hours.\nfunc High() int { return 12 }\n", 3, 2},
		{"another number in the code", strings.Replace(old, "return 12", "return 13", 1), 0, 1},
		{"a directive is gone", strings.Replace(old, "//go:generate stringer", "", 1), 0, 1},
		{"no Go any more", "package tide\n\nfunc {", 0, 0},
	} {
		s, err := grade([]Text{text}, map[string]string{"a.go": old}, map[string]string{"a.go": c.now})
		if err != nil {
			t.Fatal(err)
		}
		if s.cut != c.cut || s.kept != c.kept || s.marks != 3 || s.facts != 2 {
			t.Errorf("%s: got %+v", c.name, s)
		}
	}
}

func document(t *testing.T, name, raw string) page {
	t.Helper()
	p, err := open(name, raw)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
