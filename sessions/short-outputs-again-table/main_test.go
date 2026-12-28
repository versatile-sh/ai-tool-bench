package main

import (
	"fmt"
	"strings"
	"testing"
)

func jobsOf34(change func(job int, a, b *Side)) (map[string]map[string]Side, []string) {
	sides, jobs := map[string]map[string]Side{plain: {}, ours: {}, former: {}}, []string{}
	for n := range 34 {
		a := Side{Answers: [3]string{right, right, right}, Text: "a long text"}
		b := Side{Answers: [3]string{right, right, right}, Text: "short"}
		change(n, &a, &b)
		job := fmt.Sprintf("job-%d", n)
		jobs = append(jobs, job)
		sides[plain][job+"\tls"], sides[ours][job+"\tls"] = a, b
	}
	return sides, jobs
}

func TestTheLimitsDecide(t *testing.T) {
	for _, one := range []struct {
		about  string
		change func(job int, a, b *Side)
		lost   int
		passes bool
	}{
		{"all right", func(int, *Side, *Side) {}, 0, true},
		{"two lost", func(n int, _, b *Side) {
			if n < 2 {
				b.Answers[1] = wrong
			}
		}, 2, true},
		{"three lost", func(n int, _, b *Side) {
			if n < 3 {
				b.Answers[1] = wrong
			}
		}, 3, false},
		{"three lost, and wins do not make up for them", func(n int, a, b *Side) {
			if n < 3 {
				b.Answers[1] = wrong
			} else {
				a.Answers[2] = wrong
			}
		}, 3, false},
		{"wrong on both sides", func(n int, a, b *Side) {
			if n < 9 {
				a.Answers[0], b.Answers[0] = wrong, wrong
			}
		}, 0, true},
		{"readers are divided about three short answers", func(n int, _, b *Side) {
			if n < 3 {
				b.Answers[0] = divided
			}
		}, 3, false},
		{"the short form came in 31 sessions", func(n int, a, b *Side) {
			if n < 3 {
				b.Text = a.Text
			}
		}, 0, true},
		{"the short form came in 30 sessions", func(n int, a, b *Side) {
			if n < 4 {
				b.Text = a.Text
			}
		}, 0, false},
		{"the command did not run in four sessions", func(n int, _, b *Side) {
			if n < 4 {
				b.Text = ""
			}
		}, 0, false},
		{"one session changed a file", func(n int, _, b *Side) { b.Changed = n == 7 }, 0, false},
	} {
		sides, jobs := jobsOf34(one.change)
		for _, row := range count(sides, jobs, plain, ours) {
			if row.Command == "ls" && (row.Lost != one.lost || row.Passes() != one.passes || row.Pairs != 102) {
				t.Errorf("%s: %+v, passes %t", one.about, row, row.Passes())
			}
		}
	}
}

func TestTheOldFormIsShownAndDecidesNothing(t *testing.T) {
	sides, jobs := jobsOf34(func(int, *Side, *Side) {})
	for _, job := range jobs {
		sides[former][job+"\tls"] = Side{Answers: [3]string{wrong, right, right}, Text: "old"}
	}
	var out strings.Builder
	show(&out, append(count(sides, jobs, plain, ours), count(sides, jobs, plain, former)...), map[string]float64{}, len(jobs))
	better(&out, count(sides, jobs, former, ours))
	for _, want := range []string{
		"| `ls` | new-form | 102 of 102 | 102 of 102 | 0 | 0 | 34 of 34 | 0 | 170 for 374 | Claude reads it as well |",
		"| `ls` | old-form | 102 of 102 | 68 of 102 | 34 | 0 | 34 of 34 | 0 | 102 for 374 | decides nothing |",
		"- `ls`: 34 right only from the new form, 0 only from the old one.",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no line %q in %s", want, out.String())
		}
	}
}

func TestTheThreeKindsOfLsCountTogether(t *testing.T) {
	for name, want := range map[string]string{"ls": "ls", "ls -R": "ls", "ls -l": "ls", "find": "find", "git diff": "git diff"} {
		if got := kind(name); got != want {
			t.Errorf("%s: %s", name, got)
		}
	}
}
