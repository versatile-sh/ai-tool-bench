package blind

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func answers(job string, right, wrong int, outside bool) (out []Answer) {
	for i := range right + wrong {
		out = append(out, Answer{Job: job, Request: "1", Asked: "asked", Truth: "the **truth**\n\n**Also true:** more", Text: fmt.Sprintf("answer <%d> %t", i, outside), Passed: i < right, Outside: outside})
	}
	return out
}

func TestASheetAsksSeveralTimesAboutOneJob(t *testing.T) {
	first := slices.Concat(answers("a", 9, 0, false), answers("a", 9, 9, true), answers("b", 9, 1, false), answers("too few", 2, 1, false))
	second := slices.Concat(answers("c", 9, 0, false), answers("d", 9, 9, false))
	drawn, err := Draw([][]Answer{first, second}, 4, 5, "seed")
	if err != nil {
		t.Fatal(err)
	}
	jobs, wrong := []string{}, map[string]int{}
	for i, a := range drawn {
		if i%5 == 0 {
			jobs = append(jobs, a.Job)
		}
		if a.Job != jobs[len(jobs)-1] {
			t.Errorf("answer %d belongs to %s and stands below %s", i+1, a.Job, jobs[len(jobs)-1])
		}
		if !a.Passed {
			wrong[a.Job]++
		}
	}
	if len(drawn) != 20 || jobs[1] != "d" || jobs[3] != "c" || slices.Contains(jobs, "too few") {
		t.Errorf("the pools do not give a job in turn, or a job without a wrong answer comes too early: %v", jobs)
	}
	if wrong["a"] < 1 || wrong["a"] > 3 || wrong["b"] != 1 || wrong["c"] != 0 || wrong["d"] < 1 || wrong["d"] > 3 {
		t.Errorf("wrong answers: %v", wrong)
	}
	again, _ := Draw([][]Answer{first, second}, 4, 5, "seed")
	if other, _ := Draw([][]Answer{first, second}, 4, 5, "another"); !slices.Equal(drawn, again) || slices.Equal(drawn, other) {
		t.Error("the text of the draw does not fix it")
	}
	if _, err := Draw([][]Answer{first}, 1, 2, "seed"); err == nil {
		t.Error("with two answers a person knows that one of them is wrong")
	}
}

func TestTheOriginOfAnAnswerDoesNotTellItsVerdict(t *testing.T) {
	origins := map[bool]map[bool]bool{true: {}, false: {}}
	pool := slices.Concat(answers("a", 9, 9, false), answers("b", 9, 0, false), answers("a", 9, 9, true), answers("b", 9, 9, true))
	drawn, err := Draw([][]Answer{pool}, 2, 5, "seed")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range drawn {
		origins[a.Outside][a.Passed] = true
	}
	if len(origins[true]) != 2 || len(origins[false]) != 2 {
		t.Errorf("recorded or written on purpose already says right or wrong: %v", origins)
	}
}

func TestTheSheetShowsNoVerdictAndNoMarkup(t *testing.T) {
	page, key, err := Sheet(slices.Concat(answers("job-name", 1, 1, false), answers("job-name", 1, 0, true)))
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	if strings.Contains(text, "<0>") || !strings.Contains(text, "answer &lt;0&gt;") {
		t.Error("the text of an answer is not escaped")
	}
	for _, m := range key.Answers {
		if strings.Contains(text, m.ID) || strings.Contains(text, m.Job) {
			t.Error("the sheet names the id or the job of the key")
		}
	}
	if strings.Count(text, "<pre>the truth</pre>") != 1 || !strings.Contains(text, "<pre>Also true: more</pre>") {
		t.Error("what is true does not stand once above the answers, with the rest folded away")
	}
	recorded, outside := key.Verdicts(false), key.Verdicts(true)
	if len(recorded) != 2 || !recorded[1] || recorded[2] || len(outside) != 1 || !outside[3] {
		t.Errorf("the key has %v and %v", recorded, outside)
	}
}

func TestMarksAreReadStrictly(t *testing.T) {
	got, err := Marks("1 yes\n2 NO\n3 skip")
	if err != nil || len(got) != 2 || !got[1] || got[2] {
		t.Errorf("%v %v", got, err)
	}
	for _, bad := range []string{"1", "one yes", "1 maybe", "1 yes 1 no"} {
		if _, err := Marks(bad); err == nil {
			t.Errorf("%q is accepted", bad)
		}
	}
}

func TestAgreementIsCountedBeyondChance(t *testing.T) {
	first := map[int]bool{1: true, 2: true, 3: false, 4: false, 5: true}
	a, err := Compare(first, map[int]bool{1: true, 2: false, 3: false, 4: false, 9: true})
	if err != nil || a.Same != 3 || a.Of != 4 || !slices.Equal(a.OnlyFirst, []int{2}) || math.Abs(a.Kappa-0.5) > 1e-9 {
		t.Errorf("%+v %v", a, err)
	}
	if _, err := Compare(first, map[int]bool{7: true}); err == nil {
		t.Error("nothing in common and no error")
	}
}

func TestFreeAnswersComeFromARecordingWithoutTheSide(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("truth/a.md", "the truth\n")
	write("sessions.json", `{"tasks": {"a": {"requests": [{"id": "x", "text": "why?"}]}, "b": {}},
		"sessions": [{"task": "a", "arm": "tool-one", "status": "ended", "request": {"id": "x"}, "reply": "because", "correct": true},
			{"task": "a", "status": "limit", "request": {"id": "x"}, "reply": "bec"}, {"task": "b", "status": "ended", "reply": "done"}]}`)
	got, err := FromSessions(filepath.Join(dir, "sessions.json"), filepath.Join(dir, "truth"))
	want := []Answer{{Job: "a", Request: "x", Asked: "why?", Truth: "the truth", Text: "because", Passed: true}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%+v %v", got, err)
	}
	page, _, err := Sheet(got)
	if err != nil || strings.Contains(string(page), "tool-one") {
		t.Errorf("the side is on the sheet: %v", err)
	}
}

func TestAReaderGetsEveryFinishedChangeAndNoVerdict(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := errors.Join(os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755), os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	const recording = `{"tasks": {"a": {"requests": [{"id": "x", "text": " swap them\n"}]}}, "sessions": [
		{"task": "a", "arm": "tool-one", "request": {"id": "x"}, "diff": "1/changes.diff", "correct": true},
		{"task": "a", "arm": "tool-two", "request": {"id": "x"}, "diff": "2/changes.diff"},
		{"task": "a", "request": {"id": "x"}, "diff": "empty/changes.diff"}, {"task": "a", "request": {"id": "x"}},
		{"task": "without a text", "request": {"id": "x"}, "diff": "1/changes.diff", "correct": true}]}`
	write("sessions.json", recording)
	write("passed/a.md", "what is true\n")
	write("1/changes.diff", "- a\n+ b\n")
	write("2/changes.diff", "- a\n+ c\n")
	write("empty/changes.diff", "")
	got, err := Passed(filepath.Join(dir, "sessions.json"), filepath.Join(dir, "passed"))
	want := []Answer{
		{Job: "a", Request: "x", Asked: "swap them", Truth: "what is true", Text: "- a\n+ b\n", Passed: true},
		{Job: "a", Request: "x", Asked: "swap them", Truth: "what is true", Text: "- a\n+ c\n"},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%+v %v", got, err)
	}
	if err := Pack(got, filepath.Join(dir, "read"), func(string) string { return "" }); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(dir, "read", "a.md"))
	if text := string(page); err != nil || !strings.Contains(text, "+ b") || !strings.Contains(text, "+ c") || strings.Contains(text, "tool-") || strings.Contains(text, "true}") {
		t.Errorf("a reader gets %s %v", text, err)
	}
	write("sessions.json", strings.Replace(recording, `[{"id": "x"`, `[{"id": "y"`, 1))
	if got, err := Passed(filepath.Join(dir, "sessions.json"), filepath.Join(dir, "passed")); err == nil {
		t.Errorf("a change is read without its request: %+v", got)
	}
	write("sessions.json", strings.Replace(recording, "2/changes", "3/changes", 1))
	if got, err := Passed(filepath.Join(dir, "sessions.json"), filepath.Join(dir, "passed")); err == nil {
		t.Errorf("a change without its file is left out in silence: %+v", got)
	}
}

func TestOnlyUnclearChangesOfARecordingAreRead(t *testing.T) {
	dir := t.TempDir()
	file, truths := filepath.Join(dir, "sessions.json"), filepath.Join(dir, "changes")
	read := func(old, new string) ([]Answer, error) {
		t.Helper()
		text := `{"tasks": {"a": {"requests": [{"id": "x", "text": " swap them\n"}]}}, "sessions": [
			{"task": "a", "arm": "tool-one", "status": "ended", "request": {"id": "x"}, "reply": "done", "unclear": "a.go, line 3\n+ b"},
			{"task": "a", "status": "ended", "request": {"id": "x"}, "reply": "done", "correct": true}, {"task": "b", "status": "ended", "reply": "done"}]}`
		if err := os.WriteFile(file, []byte(strings.Replace(text, old, new, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		return Changes(file, truths)
	}
	if err := os.Mkdir(truths, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := read("", ""); err == nil || !strings.Contains(err.Error(), "need a text about its job") {
		t.Errorf("a change is read without a text about its job: %+v %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(truths, "a.md"), []byte("the places\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := read("", "")
	want := []Answer{{Job: "a", Request: "x", Asked: "swap them", Truth: "the places", Text: "a.go, line 3\n+ b"}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%+v %v", got, err)
	}
	if got, err := read(`"id": "x", "text"`, `"id": "y", "text"`); err == nil {
		t.Errorf("a change is read without its request: %+v", got)
	}
}

func TestAJobWithOneFixedRequestCanWaitForItsReaders(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, "sessions.json")
	held := `{"tasks": {"page": {"prompt": " which address? \n"}}, "sessions": [{"task": "page", "unclear": "/a%2Fb"}, {"task": "page"}]}`
	if err := errors.Join(os.WriteFile(file, []byte(held), 0o600), os.WriteFile(filepath.Join(folder, "page.md"), []byte("it is /a/b"), 0o600)); err != nil {
		t.Fatal(err)
	}
	got, err := Changes(file, folder)
	if err != nil || len(got) != 1 || got[0].Asked != "which address?" || got[0].Text != "/a%2Fb" {
		t.Errorf("%+v, %v", got, err)
	}
}
