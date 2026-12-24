package session

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const threeFacts = `
[[read]]
id = "code"
pattern = '\b405\b'
place = "task:notes.go#2"
quote = "w.WriteHeader(405)"
right = ["WriteHeader(405)"]
wrong = ["WriteHeader(4050)"]
[[answer]]
id = "code"
pattern = 'not\s+allowed'
place = "task:notes.go"
quote = "w.WriteHeader(405)"
right = ["It is Not\nallowed."]
wrong = ["It is allowed."]
[[answer]]
id = "more"
pattern = 'header'
place = "task:notes.go"
quote = "w.WriteHeader(405)"
right = ["the header"]
wrong = ["the body"]
requests = ["long"]
[[mistake]]
id = "404"
pattern = '\b404\b'
place = "task:notes.go"
quote = "w.WriteHeader(405)"
right = ["a 404"]
wrong = ["a 405"]
`

func withFacts(t *testing.T, facts string) string {
	t.Helper()
	dir := withRequests(t, strings.Replace(smallTask, `prompt = "do it"`, "", 1), twoRequests)
	for name, text := range map[string]string{factsFile: facts, "notes.go": "// 405\n\tw.WriteHeader(405)\n"} {
		if err := os.WriteFile(filepath.Join(dir, "tasks", "one", name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestFactsAreJudgedApartInWhatWasReadAndInTheAnswer(t *testing.T) {
	p, err := load(t, withFacts(t, threeFacts))
	if err != nil {
		t.Fatal(err)
	}
	task := p.Queue[0]
	if err := task.Proven(""); err != nil {
		t.Error(err)
	}
	got := task.Facts.judge("nothing here", "It is not\nallowed, so a 404.", "rough")
	if got.Read.Kept != 0 || !slices.Equal(got.Read.Missing, []string{"code"}) || got.Answer.Kept != 1 || got.Answer.Of != 1 || !slices.Equal(got.Mistakes.Found, []string{"404"}) {
		t.Errorf("%+v %+v %+v", got.Read, got.Answer, got.Mistakes)
	}
	if got = task.Facts.judge("12\tw.WriteHeader(405)", "NOT ALLOWED", "long"); got.Read.Kept != 1 || got.Answer.Kept != 1 || got.Answer.Of != 2 || len(got.Mistakes.Found) != 0 {
		t.Errorf("%+v %+v %+v", got.Read, got.Answer, got.Mistakes)
	}
	m := Measures{}
	m.keep(got)
	if *m.FactsRead != 100 || *m.FactsAnswer != 50 || *m.AnswerMistakes != 0 {
		t.Errorf("%+v", m)
	}
}

func TestVagueFactsAreRefused(t *testing.T) {
	for name, c := range map[string][2]string{
		"a pattern that finds a wrong example": {`'\b405\b'`, `'405'`},
		"a pattern that misses a right one":    {`'header'`, `'headers'`},
		"a broken pattern":                     {`'header'`, `'('`},
		"no example":                           {`wrong = ["the body"]`, ""},
		"no quote":                             {`quote = "w.WriteHeader(405)"`, ""},
		"another request":                      {`["long"]`, `["other"]`},
		"twice":                                {`id = "more"`, `id = "code"`},
		"unknown field":                        {`id = "more"`, "id = \"more\"\nmood = 1"},
	} {
		if _, err := load(t, withFacts(t, strings.Replace(threeFacts, c[0], c[1], 1))); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	for name, c := range map[string][2]string{
		"another line": {"notes.go#2", "notes.go#1"}, "no such line": {"notes.go#2", "notes.go#9"},
		"no such file": {"notes.go#2", "other.go"}, "another quote": {`quote = "w.WriteHeader(405)"`, `quote = "w.WriteHeader(406)"`},
		"no library": {"task:notes.go#2", "notes.go"},
	} {
		p, err := load(t, withFacts(t, strings.Replace(threeFacts, c[0], c[1], 1)))
		if err != nil {
			t.Fatal(err)
		}
		if p.Queue[0].Proven("") == nil {
			t.Errorf("%s was taken as proof", name)
		}
	}
}

func TestFactsCanBeWrittenAfterTheRecording(t *testing.T) {
	dir := withFacts(t, threeFacts)
	before := settingsOf(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "tasks", "one", factsFile), []byte(threeFacts+"\n# later"), 0o600); err != nil {
		t.Fatal(err)
	}
	if settingsOf(t, dir) != before {
		t.Error("the facts are a part of the settings")
	}
	s := newStage()
	s.say = func(string, sandbox.Box) ([]string, int) {
		return []string{asks(0), calls(10, "a"), strings.Replace(returns(20, "a"), `"ok"`, `[{"type":"text","text":"WriteHeader(405)"}]`, 1), strings.Replace(goodEnd, `"hi"`, `"not allowed"`, 1)}, 0
	}
	r := recorder(t, s, 1, 100)
	rec := record(t, r)
	p, err := load(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	r.Plan.Queue[0].Facts = p.Queue[0].Facts
	if err := errors.Join(r.Plan.readStreams(rec, r.Out), r.Plan.judgeFacts(rec, r.Out)); err != nil {
		t.Fatal(err)
	}
	for _, m := range rec.Measures() {
		if m.FactsRead == nil || *m.FactsRead != 100 || *m.FactsAnswer != 100 || len(rec.Sessions[0].Facts.SHA256) != 64 {
			t.Errorf("%s: %+v", m.Arm, rec.Sessions[0].Facts)
		}
	}
}
