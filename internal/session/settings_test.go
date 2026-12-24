package session

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

const recordedSettings = "../../sessions/settings.json"

func TestTheJobsOfARunningRecordingDidNotChange(t *testing.T) {
	all, err := sessionPlan(t, "plan.toml").prints()
	if err != nil {
		t.Fatal(err)
	}
	now := all.work
	if os.Getenv("WRITE_SETTINGS") != "" {
		raw, err := json.MarshalIndent(now, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(recordedSettings, append(raw, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(recordedSettings)
	if err != nil {
		t.Fatal(err)
	}
	var recorded map[string]string
	if err := json.Unmarshal(raw, &recorded); err != nil {
		t.Fatal(err)
	}
	if len(recorded) < 18 {
		t.Fatalf("%d jobs", len(recorded))
	}
	for _, job := range slices.Sorted(maps.Keys(recorded)) {
		if now[job] != recorded[job] {
			t.Errorf("%s: a session recorded before this change can no longer be continued or compared", job)
		}
	}
}

func TestTheFirstWayToWriteTheSettingsIsStillKnown(t *testing.T) {
	r := recorder(t, newStage(), 1, 100)
	job := &r.Plan.Queue[0]
	job.Prompt, job.Requests = "", []Wording{{ID: "a", Style: Styles[0], Text: "do it"}, {ID: "b", Style: Styles[1], Text: "please do it"}}
	record(t, r)
	now, err := r.Plan.prints()
	if err != nil {
		t.Fatal(err)
	}
	raw, rec := saved(t, r)
	if old := strings.ReplaceAll(string(raw), now.work[job.ID], now.allWords[job.ID]); old == string(raw) || rec.Sessions[0].WorkSettings != now.work[job.ID] {
		t.Fatal("both ways are the same")
	} else {
		write(t, r.file(), old)
	}
	if _, err := r.Plan.Read(r.Out); err != nil {
		t.Error(err)
	}
	job.Requests[1].Text = "please"
	if _, err := r.Plan.Read(r.Out); err == nil || !strings.Contains(err.Error(), "other settings") {
		t.Errorf("the first way holds the words of all runs, and other words gave %v", err)
	}
}

func TestWordingsOfLaterRunsCanStillChange(t *testing.T) {
	r := recorder(t, newStage(), 1, 100)
	job := &r.Plan.Queue[0]
	first := Wording{ID: "a", Style: Styles[0], Text: "do it"}
	job.Prompt, job.Requests = "", []Wording{first, {ID: "b", Style: Styles[1], Text: "please do it"}}
	record(t, r)
	job.Origin, job.Requests = "elsewhere", []Wording{first, {ID: "b", Style: Styles[2], Text: "please do it today"}, {ID: "c", Style: Styles[0], Text: "do"}}
	if _, err := r.Plan.Read(r.Out); err != nil {
		t.Errorf("words that nobody has heard yet changed: %v", err)
	}
	r.Size.Runs = 3
	if rec := record(t, r); len(rec.Comparable()) != 9 {
		t.Errorf("%d sessions", len(rec.Comparable()))
	}
	said := job.Requests
	for name, requests := range map[string][]Wording{
		"other words": {first, said[1], {ID: "c", Style: Styles[0], Text: "do not"}}, "another order": {said[1], first, said[2]}, "fewer": said[:2], "a prompt": nil,
	} {
		if job.Requests = requests; requests == nil {
			job.Prompt = first.Text
		}
		if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), "other settings") {
			t.Errorf("%s: went on with %v", name, err)
		}
		job.Prompt = ""
	}
}
