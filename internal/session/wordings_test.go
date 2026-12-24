package session

import (
	"cmp"
	"strings"
	"testing"
)

func TestTheStylesOfTheRunsAreDrawnBefore(t *testing.T) {
	job := Task{Requests: []Wording{{ID: "s1", Style: "short", Text: "a"}, {ID: "m1", Style: "middle", Text: "b"}, {ID: "s2", Style: "short", Text: "c"}, {ID: "d1", Style: "detailed", Text: "d"}}}
	for letters, want := range map[string]string{"": "s1 m1 s2 d1 s1", "ssm": "s1 s2 m1 d1 s1", "dms": "d1 m1 s1 s2 d1", "mms": "m1 - s1 s2 d1"} {
		got := []string{}
		if job.order = nil; letters != "" {
			job.arrange(letters)
		}
		for run := 1; run <= 5; run++ {
			asked, wording := job.asked(run)
			if (asked.Prompt == "") != (wording.ID == "") {
				t.Errorf("%q, run %d asks %q of %q", letters, run, asked.Prompt, wording.ID)
			}
			got = append(got, cmp.Or(wording.ID, "-"))
		}
		if text := strings.Join(got, " "); text != want {
			t.Errorf("%q gives %s, want %s", letters, text, want)
		}
	}
}

func TestAPlanWithAWrongOrderIsRefused(t *testing.T) {
	r := recorder(t, newStage(), 2, 100)
	job := &r.Plan.Queue[0]
	for _, letters := range []string{"", "x", "short", "s"} {
		if r.Plan.Order = map[string]string{job.ID: letters}; r.Plan.arrange() == nil {
			t.Errorf("%q was accepted for a job with a prompt", letters)
		}
	}
	job.Prompt, job.Requests = "", []Wording{{ID: "a", Style: "short", Text: "do"}, {ID: "b", Style: "middle", Text: "please do"}}
	for _, letters := range []string{"", "x", "short"} {
		if r.Plan.Order = map[string]string{job.ID: letters}; r.Plan.arrange() == nil {
			t.Errorf("%q was accepted", letters)
		}
	}
	if r.Plan.Order = map[string]string{"nobody": "s"}; r.Plan.arrange() == nil {
		t.Error("a job that does not exist got an order")
	}
	before, err := r.Plan.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	if r.Plan.Order = map[string]string{job.ID: "ss"}; r.Plan.arrange() != nil {
		t.Fatal("a style that is still missing is no fault of the plan")
	}
	if after, err := r.Plan.Fingerprint(); err != nil || after != before {
		t.Errorf("an order is another plan: %v", err)
	}
	if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), "run 2") {
		t.Errorf("a run without words gave %v", err)
	}
	if r.Plan.Order[job.ID] = "ms"; r.Plan.arrange() != nil {
		t.Fatal("a right order was refused")
	}
	for _, row := range record(t, r).Sessions {
		if want := []string{"b", "a"}[row.Run-1]; row.Request.ID != want {
			t.Errorf("run %d asked %s", row.Run, row.Request.ID)
		}
	}
}

func TestEveryRunOfTheWholeRecordingHasADrawnStyle(t *testing.T) {
	p, waiting := realPlan(t), 0
	normal := p.Sizes["normal"]
	for _, task := range p.Queue {
		if n := normal.RunsFor(task.ID); len(p.Order[task.ID]) != n {
			t.Errorf("%s has %d runs and the order %q", task.ID, n, p.Order[task.ID])
		}
		if first, _ := task.asked(1); first.Prompt == "" {
			t.Errorf("%s cannot start", task.ID)
		}
		for _, at := range task.order {
			if at == missing {
				waiting++
			}
		}
	}
	if len(p.Order) != len(p.Queue) {
		t.Errorf("%d orders for %d jobs", len(p.Order), len(p.Queue))
	}
	t.Logf("the whole recording waits for %d more wordings", waiting)
}
