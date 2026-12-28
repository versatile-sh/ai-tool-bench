package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func twenty(change func(job int, a, b *Side)) (map[string]map[string]Side, []string) {
	sides, jobs := map[string]map[string]Side{plain: {}, ours: {}}, []string{}
	for n := range 20 {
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
		{"the short form came in 18 sessions", func(n int, a, b *Side) {
			if n < 2 {
				b.Text = a.Text
			}
		}, 0, true},
		{"the short form came in 17 sessions", func(n int, a, b *Side) {
			if n < 3 {
				b.Text = a.Text
			}
		}, 0, false},
		{"the command did not run in three sessions", func(n int, _, b *Side) {
			if n < 3 {
				b.Text = ""
			}
		}, 0, false},
		{"one session changed a file", func(n int, _, b *Side) { b.Changed = n == 7 }, 0, false},
	} {
		sides, jobs := twenty(one.change)
		for _, row := range count(sides, jobs) {
			if row.Command == "ls" && (row.Lost != one.lost || row.Passes() != one.passes || row.Pairs != 60) {
				t.Errorf("%s: %+v, passes %t", one.about, row, row.Passes())
			}
		}
	}
}

func TestAStreamSaysWhatClaudeGot(t *testing.T) {
	stream := `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","input":{"command":"ls src"}}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"a b"}]}}
{"type":"user","message":{"content":"a plain message"}}
{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t2","input":{"command":"ls src"}},{"type":"tool_use","id":"t3","input":{"command":"ls doc"}}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t2","content":"again"},{"type":"tool_result","tool_use_id":"t3","content":[{"type":"text","text":"c"}]}]}}
`
	got, err := follow(strings.NewReader(stream))
	if err != nil || len(got) != 2 || got["ls src"] != "a b" || got["ls doc"] != "c" {
		t.Errorf("%v: %q", err, got)
	}
}

func TestTheWordsOfTheReadersAreChecked(t *testing.T) {
	name := filepath.Join(t.TempDir(), readFile)
	for text, want := range map[string]string{"x right right\n": right, "x wrong wrong\n": wrong, "x right wrong\n": divided, "x right\n": "", "x yes no\n": ""} {
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := readings(name)
		if (err != nil) != (want == "") || got["x"] != want {
			t.Errorf("%q: %v, %q", text, err, got["x"])
		}
	}
}

func TestWhatTheJudgePrintsIsRead(t *testing.T) {
	said, shown := verdicts("PASS ls 1\nFAIL ls -R 2\nUNCLEAR git diff 3\nREAD git diff 3: Which? | B: x\nPASS nothing changed\n")
	if said["ls 1"] != right || said["ls -R 2"] != wrong || said["git diff 3"] != open || said["nothing changed"] != right || shown["git diff 3"] != "Which? | B: x" {
		t.Errorf("%q %q", said, shown)
	}
}

func TestArrived(t *testing.T) {
	for _, one := range []struct {
		before, after string
		is            bool
	}{
		{"a\nb\nc", "a b c", true},
		{"some/b\nsome/c", "in some: b c", true},
		{"a\nb\nc", "c\na\nb", false},
		{"a\nb", "a\nb", false},
		{"a b", "a note and a b", false},
		{"a b", "", false},
	} {
		if arrived(one.before, one.after) != one.is {
			t.Errorf("%q and %q", one.before, one.after)
		}
	}
}
