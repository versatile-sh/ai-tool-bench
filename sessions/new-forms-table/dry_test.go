//go:build dry

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/pairs"
	"github.com/versatile-sh/ai-tool-bench/internal/rehearse"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

var few = fakemodel.Usage{Input: 9, Output: 40}

func TestMain(m *testing.M) {
	sandbox.Limit(4)
	os.Exit(m.Run())
}

func factsOf(t *testing.T, p *session.Plan, id string) []pairs.Fact {
	t.Helper()
	facts, err := pairs.Facts(p, id)
	if err != nil {
		t.Fatal(err)
	}
	return facts
}

func three(one pairs.Fact, say func(i int, answer string) string) string {
	out := "Here it is.\n"
	for i, q := range one.Questions {
		out += fmt.Sprintf("\n%d: %s", i+1, say(i, q.Answer))
	}
	return out
}

func rightly(one pairs.Fact) string {
	return three(one, func(_ int, answer string) string { return answer })
}

func job(id string, usd float64) session.Size {
	return session.Size{Runs: 1, Tasks: []string{id}, MaxTotalUSD: usd}
}

// back turns a short form into the plain output again, with the program that made it.
func back(t *testing.T, p *session.Plan, one pairs.Fact, short string) string {
	t.Helper()
	unit := kind(one.Name)
	if one.Name == "grep -l" {
		unit = "joined"
	}
	dir, err := inputs.Fetch(t.Context(), unit, p.Inputs[unit].Pin())
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), filepath.Join(dir, "setsuzoku-"+unit+"-linux-x86_64"), "--back")
	cmd.Dir, cmd.Stdin = t.TempDir(), strings.NewReader(short)
	out, err := cmd.Output()
	if err != nil {
		t.Errorf("%s: %v", one.Command, err)
	}
	return string(out)
}

func whole(word, text string) bool {
	return regexp.MustCompile(`(^|[^\w.-])` + regexp.QuoteMeta(word) + `($|[^\w-])`).MatchString(text)
}

// stands says whether each part of the answer stands in the text letter by letter.
func stands(answer, about, text string) bool {
	if strings.Contains(text, answer) && about != "number" {
		return true
	}
	return !slices.ContainsFunc(strings.Split(answer, ", "), func(part string) bool {
		return !whole(part, text) && !(len(part) == 7 && strings.Contains(text, "commit "+part))
	})
}

func sorted(text string) []string {
	return slices.Sorted(strings.Lines(strings.TrimRight(text, "\n") + "\n"))
}

// ripgrep and grep -r print the files in the order in which they find them, and no question asks about it.
func theSame(one pairs.Fact, wanted asked, text string) bool {
	if one.Name == "rg" || strings.Contains(one.Command, "grep -r") {
		return len(text) == wanted.Characters
	}
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:]) == wanted.SHA256
}

// All 70 sessions run with a played model that answers rightly. No byte goes to a real one.
func TestDryEverySessionPassesAndTheShortFormArrives(t *testing.T) {
	program, out, queue := rehearse.Program(t), t.TempDir(), loaded(t).Queue
	if kept := os.Getenv("KEEP"); kept != "" {
		out = kept
	}
	places := map[string]int{}
	for _, task := range queue {
		t.Run(task.ID, func(t *testing.T) {
			p := rehearse.Loaded(t, planFile)
			facts := factsOf(t, p, task.ID)
			r := rehearse.Recorder(t, p, program, out, rehearse.Script(facts, few, 0, rightly), job(task.ID, 14), time.Now)
			rec, err := r.Record(t.Context())
			if err != nil {
				t.Fatalf("%v: %s", err, r.Log)
			}
			texts := map[string]map[string]string{}
			for _, row := range rec.Comparable() {
				if row.Task != task.ID {
					continue
				}
				if !row.Passed || !row.Correct || row.LinesAdded+row.LinesRemoved > 0 || len(row.Checks) != 13 {
					t.Errorf("%s: passed %t, %d checks, %s", row.Arm, row.Passed, len(row.Checks), row.CheckOutput)
				}
				if texts[row.Arm], err = pairs.Handed(filepath.Join(out, row.Stream)); err != nil {
					t.Fatal(err)
				}
			}
			for n, one := range facts {
				plain, short := texts[test.Plain][one.Command], texts[test.Short][one.Command]
				if !theSame(one, outputsOf(t, task)[n], plain+"\n") {
					t.Errorf("%s: the plain output is not the one that the answers come from", one.Command)
				}
				if !pairs.Arrived(plain, short) {
					t.Errorf("%s: %d characters without a tool and %d with it", one.Command, len(plain), len(short))
					continue
				}
				if !slices.Equal(sorted(back(t, p, one, short)), sorted(plain)) {
					t.Errorf("%s: the way back does not give the plain output", one.Command)
				}
				for i, q := range one.Questions {
					inPlain, inShort := stands(q.Answer, q.About, plain), stands(q.Answer, q.About, short)
					places[fmt.Sprintf("%s, %s: in the plain output %t, in the short form %t", kind(one.Name), q.About, inPlain, inShort)]++
					if inShort && !inPlain || q.About == "words" && !inShort {
						t.Errorf("%s %d: %q stands in the plain output %t and in the short form %t", one.Command, i+1, q.Answer, inPlain, inShort)
					}
				}
				t.Logf("%s: %d, short %d characters", one.Command, len(plain), len(short))
			}
		})
	}
	t.Log(places)
	var table bytes.Buffer
	if err := test.Tell(&table, rehearse.Loaded(t, planFile), out, false); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(table.String(), "| 102 of 102 | 102 of 102 | 0 | 0 | 34 of 34 | 0 |"); got != len(test.Kinds) {
		t.Errorf("%d kinds are right: %s", got, table.String())
	}
	t.Log(table.String())
}

func judged(t *testing.T, program, id string, reply func(pairs.Fact) string) []string {
	t.Helper()
	p, out := rehearse.Loaded(t, planFile), t.TempDir()
	r := rehearse.Recorder(t, p, program, out, rehearse.Script(factsOf(t, p, id), few, 0, reply), job(id, 14), time.Now)
	rec, err := r.Record(t.Context())
	if err != nil || len(rec.Comparable()) != 2 {
		t.Fatalf("%v: %s", err, r.Log)
	}
	texts := []string{}
	for _, row := range rec.Comparable() {
		texts = append(texts, read(t, filepath.Join(out, row.CheckOutput)))
	}
	if err := test.Tell(&bytes.Buffer{}, rehearse.Loaded(t, planFile), out, false); err == nil || !strings.Contains(err.Error(), "not complete") {
		t.Errorf("a recording with one job was counted: %v", err)
	}
	return texts
}

func TestDryTheJudgeTakesOtherWordingsAndRefusesWrongAnswers(t *testing.T) {
	program, tasks := rehearse.Program(t), loaded(t).Sizes[test.Size].Tasks
	for _, one := range []struct {
		about                string
		say                  func(one pairs.Fact, i int, answer string) string
		right, wrong, unread int
	}{
		{"in code marks", func(_ pairs.Fact, _ int, a string) string { return "`" + a + "`" }, 13, 0, 0},
		{"in bold", func(_ pairs.Fact, _ int, a string) string { return "**" + a + "**" }, 13, 0, 0},
		{"with a full stop behind", func(_ pairs.Fact, _ int, a string) string { return a + "." }, 13, 0, 0},
		{"the lists turned around", func(_ pairs.Fact, i int, a string) string {
			parts := strings.Split(a, ", ")
			if regexp.MustCompile(`^[0-9a-f]{7}, [A-Z]`).MatchString(a) {
				return a
			}
			slices.Reverse(parts)
			return strings.Join(parts, ", ")
		}, 13, 0, 0},
		{"the answer of the question before or after", func(f pairs.Fact, i int, _ string) string { return f.Questions[(i+1)%3].Answer }, 1, -1, -1},
		{"a sentence", func(_ pairs.Fact, _ int, a string) string { return "I think it is " + a }, 1, 0, 12},
		{"nothing", func(pairs.Fact, int, string) string { return "" }, 1, 0, 12},
	} {
		for _, id := range tasks[:3] {
			for _, text := range judged(t, program, id, func(f pairs.Fact) string {
				return three(f, func(i int, answer string) string { return one.say(f, i, answer) })
			}) {
				right, wrong, unread := strings.Count(text, "PASS "), strings.Count(text, "FAIL "), strings.Count(text, "UNCLEAR ")
				if right != one.right || one.wrong >= 0 && (wrong != one.wrong || unread != one.unread) || strings.Count(text, "READ ") != unread {
					t.Errorf("%s, %s: %d right, %d wrong, %d for readers: %s", id, one.about, right, wrong, unread, text)
				}
			}
		}
	}
}

func dear(p *session.Plan, usd float64) fakemodel.Usage {
	return fakemodel.Usage{Input: 1, Output: int(usd / 8 / p.Prices[p.Model].Output * 1e6)}
}

func TestDryTheTestStopsAtItsPrice(t *testing.T) {
	program, out := rehearse.Program(t), t.TempDir()
	for range 2 {
		p := rehearse.Loaded(t, planFile)
		size := p.Sizes[test.Size]
		r := rehearse.Recorder(t, p, program, out, rehearse.Script(factsOf(t, p, size.Tasks[0]), dear(p, 0.95), 0, rightly), size, time.Now)
		rec, err := r.Record(t.Context())
		total := 0.0
		for _, row := range rec.Sessions {
			total += row.ChargedUSD
		}
		if !errors.Is(err, session.ErrBudget) || total > size.MaxTotalUSD || total < size.MaxTotalUSD-6*p.MaxSessionUSD {
			t.Fatalf("%d sessions for $%.2f: %v", len(rec.Sessions), total, err)
		}
		t.Logf("%d sessions, $%.2f", len(rec.Sessions), total)
	}
}

func TestDryAStoppedRecordingGoesOn(t *testing.T) {
	program, out := rehearse.Program(t), t.TempDir()
	p := rehearse.Loaded(t, planFile)
	id := p.Sizes["pilot"].Tasks[0]
	script := rehearse.Script(factsOf(t, p, id), few, 4000, rightly)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	r := rehearse.Recorder(t, p, program, out, script, job(id, 14), time.Now)
	r.Engine = func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
		if strings.Contains(command, `{"aibench":"start"}`) {
			time.AfterFunc(8*time.Second, stop)
		}
		return session.Containers(ctx, box, command, line)
	}
	rec, err := r.Record(ctx)
	if err == nil || len(rec.Comparable()) != 0 {
		t.Fatalf("it was not stopped: %v", err)
	}
	r = rehearse.Recorder(t, rehearse.Loaded(t, planFile), program, out, script, job(id, 14), time.Now)
	if rec, err = r.Record(t.Context()); err != nil || len(rec.Comparable()) != 2 {
		t.Fatalf("%v: %d sessions can be compared, %s", err, len(rec.Comparable()), r.Log)
	}
}

// Claude Code can show git status before the first message, and that would be one of the answers.
func TestDryNobodyShowsTheStateOfGitBefore(t *testing.T) {
	program, first := rehearse.Program(t), ""
	p := rehearse.Loaded(t, planFile)
	pilot := p.Sizes["pilot"]
	r := rehearse.Recorder(t, p, program, t.TempDir(), rehearse.Script(factsOf(t, p, pilot.Tasks[0]), few, 0, rightly), pilot, time.Now)
	r.Engine = func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
		code, err := session.Containers(ctx, box, command, line)
		if log, missing := os.ReadFile(filepath.Join(box.Work, "log.jsonl")); missing == nil {
			first, _, _ = strings.Cut(string(log), "\n")
		}
		return code, err
	}
	if _, err := r.Record(t.Context()); err != nil {
		t.Fatalf("%v: %s", err, r.Log)
	}
	if !strings.Contains(first, "Run exactly this command") || strings.Contains(first, "gitStatus") || strings.Contains(first, "Recent commits") {
		t.Errorf("the first request has no question, or the state of Git: %.2000s", first)
	}
}
