package stats

import (
	"fmt"
	"math"
	"testing"
)

func TestStudentPoint(t *testing.T) {
	for freedom, want := range map[int]float64{1: 12.7062, 5: 2.5706, 10: 2.2281, 38: 2.0244, 1000: 1.9623} {
		near(t, fmt.Sprint(freedom, " degrees of freedom"), Round(StudentPoint(freedom), 4), want)
	}
}

func jobsOf(count int, candidate Spent) []Job {
	var jobs []Job
	for i := range count {
		jobs = append(jobs, Job{Reference: Spent{20 + float64(i), 10, 8}, Candidate: candidate, Family: fmt.Sprint(i)})
	}
	return jobs
}

func TestAFailedRunIsPaidFor(t *testing.T) {
	got := PerRightResult([]Job{{Reference: Spent{20, 10, 8}, Candidate: Spent{20, 10, 10}}})
	near(t, "ten runs of 20 cents, eight right", *got.Reference, 25)
	near(t, "ten runs of 20 cents, all right", *got.Candidate, 20)
	near(t, "change", *got.Change, -20)
	if got.Low != nil || got.Words != "too few to tell" {
		t.Errorf("one family has no range: got %v, %q", got.Low, got.Words)
	}
}

func TestTheRangeLeavesOutOneFamily(t *testing.T) {
	jobs := jobsOf(6, Spent{10, 10, 8})
	got := PerRightResult(jobs)
	var logs []float64
	for left := range jobs {
		sum := 0.0
		for i := range jobs {
			if i != left {
				sum += 20 + float64(i)
			}
		}
		logs = append(logs, math.Log(50/sum))
	}
	reach := StudentPoint(5) * math.Sqrt(5.0/6*squares(logs))
	whole := math.Log(60.0 / 135)
	nearAll(t, "range", []float64{*got.Low, *got.High}, []float64{100 * math.Expm1(whole-reach), 100 * math.Expm1(whole+reach)})
	if got.Words != "less per right result" {
		t.Errorf("got %q", got.Words)
	}
	more := PerRightResult(jobsOf(6, Spent{90, 10, 8}))
	same := PerRightResult(jobsOf(6, Spent{22.5, 10, 8}))
	if more.Words != "more per right result" || same.Words != "not proven" {
		t.Errorf("got %q and %q", more.Words, same.Words)
	}
}

func TestASideWithoutRightResults(t *testing.T) {
	none := PerRightResult(jobsOf(7, Spent{10, 10, 0}))
	if none.Candidate != nil || none.Change != nil || none.Reference == nil || none.Words != "no right result" {
		t.Errorf("no right result has no number: got %+v", none)
	}
	few := PerRightResult(jobsOf(2, Spent{10, 10, 0}))
	if empty := PerRightResult(nil); few.Words != "no right result" || empty.Words != "no data" {
		t.Errorf("the order of the words: got %q and %q", few.Words, empty.Words)
	}
	jobs := jobsOf(7, Spent{10, 10, 0})
	jobs[3].Candidate.Right = 4
	one := PerRightResult(jobs)
	if one.Change == nil || one.Low != nil || one.Words != "not proven" {
		t.Errorf("one family holds every right result: got %+v", one)
	}
}
