package session

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func customer() Person {
	return Person{
		MaxTurns: 3, Neutral: "I have no wish there.", Confirm: "Yes, that is right.", Done: "Write the plan.",
		Facts: []Fact{
			{ID: "currency", Asks: [][]string{{"currenc*"}, {"which", "money"}}, Not: []string{"symbol"}, Says: "Euro only."},
			{ID: "users", Asks: [][]string{{"who", "use*"}, {"users"}}, Says: "Two clerks."},
			{ID: "deadline", Asks: [][]string{{"deadline"}, {"when", "ready"}}, Says: "By Friday."},
		},
	}
}

func given(answers []Exchange) string {
	out := []string{}
	for _, a := range answers {
		out = append(out, strings.TrimSpace(a.Label+" "+strings.Join(a.Gives, "+")))
	}
	return strings.Join(out, ", ")
}

func TestThePersonAnswersWhatWasAskedAndNothingElse(t *testing.T) {
	for _, c := range []struct{ name, message, want string }{
		{"one question", "Which currency do you need?", "currency"},
		{"a word that ends in another way", "Are several currencies possible?", "currency"},
		{"outside the sheet", "Which colour do you like?", "neutral"},
		{"a word that blocks", "Which currency symbol goes first?", "neutral"},
		{"a statement gives nothing", "I will keep the currency and the deadline in mind.", ""},
		{"a statement before the question", "The currency is in config.go. Which colour do you like?", "neutral"},
		{"two facts in one sentence", "Which currency is it, and what is the deadline?", "currency+deadline"},
		{"two sentences", "Which currency is it? When must it be ready?", "currency, deadline"},
		{"a short question needs the sentence before", "I also need the deadline. When?", "deadline"},
		{"the numbers of the agent stay", "1. Which currency?\n2. Who will use it?\n3) Which font?", "1 currency, 2 users, 3 neutral"},
		{"a title counts", "**Q1 — Currency**: one or many?\n→ Recommended: one\n\n**Q2 — Colour**: blue or red?", "Q1 currency, Q2 neutral"},
		{"a round without question marks", "Q1 - Deadline: the day it must be in use\nQ2 - Logs: where they go", "Q1 deadline, Q2 neutral"},
		{"the guess of the agent pulls nothing out", "Q1 - Colour: which one?\n-> blue, because the users know it and the deadline is near", "Q1 neutral"},
		{"a recommendation in words", "Which colour? I recommend blue, the users know it.", "neutral"},
		{"the choices belong to the question", "What should it show?\n- the users\n- the date", "users"},
		{"the advice after the choices", "Which colour?\n- red\n- blue\nI recommend blue, the users know it.", "neutral"},
		{"a heading names the subject", "## Currency\n\nIs one enough?", "currency"},
		{"code asks nothing", "Look:\n```\nx := users ? 1 : 2 // which currency?\n```\nI go on.", ""},
		{"a link asks nothing", "See https://example.com/?users=1 for more.", ""},
		{"agreement", "Does this plan look good to you?", "confirm"},
		{"agreement without a mark", "Please approve the plan and I will go on.", "confirm"},
		{"a shared understanding", "Have we reached a shared understanding?", "confirm"},
		{"agreement with a way out", "Is this correct, or would you change anything?", "confirm"},
		{"a choice is no agreement", "Should I proceed with files or with a table?", "neutral"},
		{"the right format is no agreement", "What is the right format for a date?", "neutral"},
		{"a fact comes before agreement", "Can you confirm the deadline?", "deadline"},
		{"a summary asks nothing", "So far:\n- the currency is euro\n- the deadline is Friday\nIs this right?", "confirm"},
		{"a numbered summary", "1. Currency: euro.\n2. Deadline: Friday.\n\nDid I get that right?", "confirm"},
		{"the question stands below its title", "Q1 - Currency\n\nIs one enough?\n\nQ2 - Colour\n\nWhich one?", "Q1 currency, Q2 neutral"},
		{"a kind goodbye", "All done. Let me know if you have any questions.", ""},
	} {
		if got := given(customer().Hear(c.message)); got != c.want {
			t.Errorf("%s: %q gives %q instead of %q", c.name, c.message, got, c.want)
		}
	}
}

func TestTheAnswersCanBeToldApart(t *testing.T) {
	p := customer()
	for message, want := range map[string]string{
		"Which currency?":                           "Euro only.",
		"1. Which currency?\n2. Who will use it?":   "1: Euro only.\n2: Two clerks.",
		"Which currency is it? Which colour is it?": "On \"Which currency is it?\": Euro only.\nOn \"Which colour is it?\": I have no wish there.",
	} {
		for range 3 {
			if got := say(p.Hear(message)); got != want {
				t.Errorf("%q gives %q", message, got)
			}
		}
	}
}

func TestAVaguePersonIsRefused(t *testing.T) {
	if err := customer().validate(); err != nil {
		t.Fatal(err)
	}
	for name, spoil := range map[string]func(*Person){
		"no limit":       func(p *Person) { p.MaxTurns = 0 },
		"no neutral":     func(p *Person) { p.Neutral = "" },
		"no agreement":   func(p *Person) { p.Confirm = "" },
		"no last word":   func(p *Person) { p.Done = "" },
		"no fact":        func(p *Person) { p.Facts = nil },
		"the same id":    func(p *Person) { p.Facts[1].ID = "currency" },
		"a kind as id":   func(p *Person) { p.Facts[0].ID = "neutral" },
		"no words":       func(p *Person) { p.Facts[0].Asks = [][]string{{}} },
		"two words":      func(p *Person) { p.Facts[0].Asks = [][]string{{"which money"}} },
		"nothing to say": func(p *Person) { p.Facts[0].Says = "" },
	} {
		p := customer()
		p.Facts = slices.Clone(p.Facts)
		spoil(&p)
		if p.validate() == nil {
			t.Errorf("%s is accepted", name)
		}
	}
}

func TestThePublishedPeopleAreComplete(t *testing.T) {
	files, err := filepath.Glob("../../sessions/person/*.toml")
	if err != nil {
		t.Fatal(err)
	}
	people := 0
	for _, file := range files {
		if strings.Count(filepath.Base(file), ".") > 1 {
			continue
		}
		var p Person
		if err := strict(file, &p); err != nil {
			t.Fatal(err)
		}
		if err := p.validate(); err != nil {
			t.Errorf("%s: %v", file, err)
		}
		people++
	}
	if people == 0 {
		t.Error("there is no person")
	}
}
