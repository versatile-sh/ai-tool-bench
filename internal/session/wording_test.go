package session

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const twoRequests = `
[[request]]
id = "rough"
style = "short"
text = "fix my parser pls"
[[request]]
id = "long"
style = "detailed"
text = "The parser loses the last line. Please repair it and run the tests."
`

func withRequests(t *testing.T, task, requests string) string {
	t.Helper()
	dir := written(t, smallPlan, task)
	if err := os.WriteFile(filepath.Join(dir, "tasks", "one", requestsFile), []byte(requests), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunNUsesWordingNOnEverySide(t *testing.T) {
	s := newStage()
	seen := map[string][]string{}
	s.say = func(arm string, box sandbox.Box) ([]string, int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		seen[arm] = append(seen[arm], box.Env["PROMPT"])
		return []string{goodEnd}, 0
	}
	r := recorder(t, s, 3, 100)
	r.Plan.Queue[0].Prompt = ""
	r.Plan.Queue[0].Requests = []Wording{{"rough", "short", " fix my parser pls\n"}, {"long", "detailed", "Please repair the parser."}}
	rec := record(t, r)
	for arm, prompts := range seen {
		if !slices.Equal(prompts, []string{"fix my parser pls", "Please repair the parser.", "fix my parser pls"}) {
			t.Errorf("%s was asked %q", arm, prompts)
		}
	}
	for _, m := range rec.Measures() {
		want := [3][2]string{{"rough", "short"}, {"long", "detailed"}, {"rough", "short"}}[m.Run-1]
		if m.Request != want[0] || m.RequestStyle != want[1] {
			t.Errorf("run %d has %q, %q", m.Run, m.Request, m.RequestStyle)
		}
	}
	if got := rec.Sessions[0].Request.SHA256; got != "01cd3b648d527655bad41f3775cbd71ec81a98a4b23773ce8d4fb5dd9a300f0b" {
		t.Errorf("the hash is %s", got)
	}
	if text, _ := rec.Tasks.Get("t"); len(text.Requests) != 2 {
		t.Errorf("the recording keeps %+v", text)
	}
	if box := s.boxes["check"][0]; box.Env["REPLY"] != "/work/reply.txt" {
		t.Errorf("the check gets %v", box.Env)
	}
}

func TestARequestThatBeginsWithADashIsNoOption(t *testing.T) {
	s, got := newStage(), ""
	s.say = func(_ string, box sandbox.Box) ([]string, int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		got = box.Env["PROMPT"]
		return []string{goodEnd}, 0
	}
	r := recorder(t, s, 1, 100)
	r.Plan.Queue[0].Prompt = "--name Ada is unrecognized, why?\n"
	if record(t, r); got != " --name Ada is unrecognized, why?" {
		t.Errorf("the client gets %q", got)
	}
}

func TestVagueWordingsAreRefused(t *testing.T) {
	bare := strings.Replace(smallTask, `prompt = "do it"`, "", 1)
	p, err := load(t, withRequests(t, bare, twoRequests))
	if err != nil || len(p.Queue[0].Requests) != 2 {
		t.Fatalf("%+v, %v", p, err)
	}
	for name, dir := range map[string]string{
		"a prompt too":   withRequests(t, smallTask, twoRequests),
		"no request":     withRequests(t, bare, ""),
		"another style":  withRequests(t, bare, strings.Replace(twoRequests, `"short"`, `"rude"`, 1)),
		"a repeated id":  withRequests(t, bare, strings.Replace(twoRequests, `"long"`, `"rough"`, 1)),
		"no text":        withRequests(t, bare, strings.Replace(twoRequests, "fix my parser pls", " ", 1)),
		"unknown field":  withRequests(t, bare, twoRequests+"\nmood = 1"),
		"nothing at all": written(t, smallPlan, bare),
	} {
		if _, err := load(t, dir); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if settingsOf(t, withRequests(t, bare, twoRequests)) == settingsOf(t, withRequests(t, bare, strings.Replace(twoRequests, "my", "the", 1))) {
		t.Error("another wording has the same settings")
	}
}
