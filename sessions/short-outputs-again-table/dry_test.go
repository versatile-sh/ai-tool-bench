//go:build dry

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	noSignIn = "sk-ant-oat01-this-is-no-real-sign-in"
	planName = "short-outputs-again.toml"
)

func TestMain(m *testing.M) {
	sandbox.Limit(2)
	os.Exit(m.Run())
}

func planned(t *testing.T) *session.Plan {
	t.Helper()
	p, err := session.Load(t.Context(), filepath.Join("..", planName), inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func fakeProgram(t *testing.T) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "fakemodel")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", name, "github.com/versatile-sh/ai-tool-bench/cmd/fakemodel")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return name
}

// played is a model that runs each command as it was asked to and then gives the answers that reply returns.
func played(t *testing.T, p *session.Plan, id string, usage fakemodel.Usage, wait int, reply func(n int, one fact) string) fakemodel.Script {
	t.Helper()
	facts, err := factsOf(p, id)
	if err != nil {
		t.Fatal(err)
	}
	script := fakemodel.Script{}
	for n, one := range facts {
		script.Turns = append(script.Turns,
			fakemodel.Turn{WaitMS: wait, Usage: usage, Blocks: []fakemodel.Block{{Type: "tool_use", Name: "Bash", Input: map[string]any{"command": one.Command, "description": "look"}}}},
			fakemodel.Turn{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: reply(n, one)}}})
	}
	return script
}

func rightly(_ int, one fact) string {
	return fmt.Sprintf("Here it is.\n\n1: %s\n2: %s\n3: %s", one.Questions[0].Answer, one.Questions[1].Answer, one.Questions[2].Answer)
}

func recorder(t *testing.T, p *session.Plan, program, out string, script fakemodel.Script, size session.Size) *session.Recorder {
	t.Helper()
	fake := t.TempDir()
	raw, err := json.Marshal(script)
	binary, missing := os.ReadFile(program)
	if err := errors.Join(err, missing, os.WriteFile(filepath.Join(fake, "script.json"), raw, 0o600), os.WriteFile(filepath.Join(fake, "fakemodel"), binary, 0o755)); err != nil {
		t.Fatal(err)
	}
	t.Setenv(p.SignIn.Licence, noSignIn)
	p.AgentInputs, p.Talk = append(p.AgentInputs, "fake"), "fakemodel /inputs/fake/script.json /work/log.jsonl "+p.Talk
	return &session.Recorder{
		Plan: p, Size: size, Out: out, Log: &bytes.Buffer{}, Now: time.Now, Offline: true, Engine: session.Containers,
		Busy:   func(context.Context) (float64, error) { return 0, nil },
		Lookup: func(name string) (string, bool) { return noSignIn, name == p.SignIn.Licence },
		Fetch: func(ctx context.Context, name string, in result.Input) (string, error) {
			if name == "fake" {
				return fake, nil
			}
			return inputs.Fetch(ctx, name, in)
		},
	}
}

func playedPlan(t *testing.T) *session.Plan {
	t.Helper()
	p := planned(t)
	p.AgentInputs, p.Talk = append(p.AgentInputs, "fake"), "fakemodel /inputs/fake/script.json /work/log.jsonl "+p.Talk
	return p
}

type changed struct {
	file, text string
	added      bool
	number     int
}

var (
	ofPlain = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)
	ofShort = regexp.MustCompile(`^([+-])(\d+)(?:-(\d+))?:(.*)$`)
	notes   = regexp.MustCompile(` \((?:new file|deleted file|old|similarity|dissimilarity|copy|rename|Binary).*\)$`)
)

func fromPlain(text string) []changed {
	out, name, in := []changed{}, "", false
	before, after := 0, 0
	for line := range strings.Lines(text) {
		line = strings.TrimSuffix(line, "\n")
		at := ofPlain.FindStringSubmatch(line)
		switch {
		case strings.HasPrefix(line, "diff --git "):
			_, name, _ = strings.Cut(line, " b/")
			in = false
		case at != nil:
			before, _ = strconv.Atoi(at[1])
			after, _ = strconv.Atoi(at[3])
			in = true
		case !in || line == "" || line[0] == '\\':
		case line[0] == '-':
			out = append(out, changed{name, line[1:], false, before})
			before++
		case line[0] == '+':
			out = append(out, changed{name, line[1:], true, after})
			after++
		default:
			before, after = before+1, after+1
		}
	}
	return out
}

func fromShort(text string) (out []changed, ends []string) {
	name, added, number, last := "", false, 0, ""
	end := func() {
		if last != "" && last != strconv.Itoa(number) {
			ends = append(ends, fmt.Sprintf("%s: %s and not %d", name, last, number))
		}
		last = ""
	}
	for line := range strings.Lines(text) {
		line = strings.TrimSuffix(line, "\n")
		at := ofShort.FindStringSubmatch(line)
		switch {
		case strings.HasPrefix(line, "== "):
			end()
			name = notes.ReplaceAllString(strings.TrimPrefix(line, "== "), "")
		case name == "" || strings.HasPrefix(line, "@ ") || strings.HasPrefix(line, `\ `):
		case at != nil:
			end()
			added, last = at[1] == "+", at[3]
			number, _ = strconv.Atoi(at[2])
			out = append(out, changed{name, at[4], added, number})
		default:
			number++
			out = append(out, changed{name, line, added, number})
		}
	}
	end()
	return out, ends
}

func holdsAll(t *testing.T, p *session.Plan, arm string, one fact, plainText, shortText string) error {
	t.Helper()
	word := "ls"
	switch one.Name {
	case "git diff", "git show":
		a := fromPlain(plainText)
		b, ends := fromShort(shortText)
		if len(ends) > 0 {
			return fmt.Errorf("wrong last lines: %q", ends)
		}
		if len(a) == 0 || !slices.Equal(a, b) {
			return fmt.Errorf("%d changed lines in the plain output and %d in the short one, or not the same ones", len(a), len(b))
		}
		return nil
	case "find":
		word = "find"
	}
	input := "lists_" + strings.TrimSuffix(arm, "-form")
	dir, err := inputs.Fetch(t.Context(), input, p.Inputs[input].Pin())
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(t.Context(), filepath.Join(dir, "setsuzoku-lists-linux-x86_64"), word, "--back")
	cmd.Stdin = strings.NewReader(shortText + "\n")
	back, err := cmd.Output()
	lines := func(text string) []string { return slices.Sorted(strings.Lines(strings.TrimSpace(text) + "\n")) }
	if err == nil && !slices.Equal(lines(string(back)), lines(plainText)) {
		err = errors.New("the way back does not give the plain output")
	}
	return err
}

// The order in which find prints depends on the disk, and no question asks about it.
func printedAgain(t *testing.T, p *session.Plan, id string, one fact, text string) bool {
	t.Helper()
	var outputs []struct {
		Command, SHA256 string
		Characters      int
	}
	fromJSON(t, filepath.Join(p.Dir, jobsFolder[len("../"):], id, "check", "facts.json"), &outputs)
	for _, o := range outputs {
		if o.Command != one.Command {
			continue
		}
		if one.Name == "find" {
			found := len(text) == o.Characters
			for _, q := range one.Questions {
				found = found && strings.Contains("\n"+text, "\n"+q.Answer+"\n")
			}
			return found
		}
		sum := sha256.Sum256([]byte(text))
		return hex.EncodeToString(sum[:]) == o.SHA256
	}
	return false
}

// All 105 sessions run with a played model that answers rightly. No byte goes to a real one.
func TestDryEverySessionPassesAndTheShortFormArrives(t *testing.T) {
	program, out, p := fakeProgram(t), t.TempDir(), planned(t)
	if kept := os.Getenv("KEEP"); kept != "" {
		out = kept
	}
	for _, task := range p.Queue {
		t.Run(task.ID, func(t *testing.T) {
			p := planned(t)
			r := recorder(t, p, program, out, played(t, p, task.ID, fakemodel.Usage{Input: 9, Output: 40}, 0, rightly),
				session.Size{Runs: 1, Tasks: []string{task.ID}, MaxTotalUSD: 28})
			rec, err := r.Record(t.Context())
			if err != nil {
				t.Fatalf("%v: %s", err, r.Log)
			}
			facts, err := factsOf(p, task.ID)
			if err != nil {
				t.Fatal(err)
			}
			texts := map[string]map[string]string{}
			for _, row := range rec.Comparable() {
				if row.Task != task.ID {
					continue
				}
				if !row.Passed || !row.Correct || row.LinesAdded+row.LinesRemoved > 0 || len(row.Checks) != 3*len(facts)+1 {
					t.Errorf("%s: passed %t, %d checks, %s", row.Arm, row.Passed, len(row.Checks), row.CheckOutput)
				}
				if texts[row.Arm], err = handed(filepath.Join(out, row.Stream)); err != nil {
					t.Fatal(err)
				}
			}
			for _, one := range facts {
				if !printedAgain(t, p, task.ID, one, texts[plain][one.Command]+"\n") {
					t.Errorf("%s: the plain output is not the one that the answers come from", one.Command)
				}
				for _, arm := range []string{ours, former} {
					plainText, shortText := texts[plain][one.Command], texts[arm][one.Command]
					if !arrived(plainText, shortText) {
						t.Errorf("%s: %d characters without a tool and %d with the %s", one.Command, len(plainText), len(shortText), arm)
						continue
					}
					if err := holdsAll(t, p, arm, one, plainText, shortText); err != nil {
						t.Errorf("%s, %s: %v", one.Command, arm, err)
					}
				}
				if kind(one.Name) == "ls" && texts[ours][one.Command] != texts[former][one.Command] {
					t.Errorf("%s: the two forms differ", one.Command)
				}
				t.Logf("%s: %d, new %d, old %d characters", one.Command, len(texts[plain][one.Command]), len(texts[ours][one.Command]), len(texts[former][one.Command]))
			}
		})
	}
	var table bytes.Buffer
	if err := tell(&table, playedPlan(t), out, false); err != nil {
		t.Fatal(err)
	}
	for _, arm := range []string{ours, former} {
		if got := strings.Count(table.String(), arm+" | 102 of 102 | 102 of 102 | 0 | 0 | 34 of 34 | 0 |"); got != len(commands) {
			t.Errorf("%d commands of the %s are right: %s", got, arm, table.String())
		}
	}
	t.Log(table.String())
}

func TestDryWrongAnswersAreRefusedAndOtherFormsGoToReaders(t *testing.T) {
	program, first := fakeProgram(t), planned(t).Queue[:2]
	wrongly := func(_ int, one fact) string {
		return "1: no/such/thing\n2: 99999\n3: nothing that fits here"
	}
	for _, task := range first {
		p := planned(t)
		out := t.TempDir()
		r := recorder(t, p, program, out, played(t, p, task.ID, fakemodel.Usage{Input: 9, Output: 40}, 0, wrongly),
			session.Size{Runs: 1, Tasks: []string{task.ID}, MaxTotalUSD: 28})
		rec, err := r.Record(t.Context())
		if err != nil {
			t.Fatalf("%v: %s", err, r.Log)
		}
		for _, row := range rec.Sessions {
			raw, err := os.ReadFile(filepath.Join(out, row.CheckOutput))
			text := string(raw)
			if err != nil || row.Passed || strings.Count(text, "PASS ") != 1 || !strings.Contains(text, "PASS nothing changed") || !strings.Contains(text, "READ ") {
				t.Errorf("%s %s: %v %s", row.Task, row.Arm, err, text)
			}
		}
		if err := tell(&bytes.Buffer{}, playedPlan(t), out, false); err == nil || !strings.Contains(err.Error(), "not complete") {
			t.Errorf("a recording with one job was counted: %v", err)
		}
	}
}

func dear(p *session.Plan, usd float64, turns int) fakemodel.Usage {
	return fakemodel.Usage{Input: 1, Output: int(usd / float64(turns) / p.Prices[p.Model].Output * 1e6)}
}

func TestDryTheTestStopsAtItsPrice(t *testing.T) {
	program, out, p := fakeProgram(t), t.TempDir(), planned(t)
	size := p.Sizes[size]
	for range 2 {
		p := planned(t)
		r := recorder(t, p, program, out, played(t, p, size.Tasks[0], dear(p, 0.95, 8), 0, rightly), size)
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

func TestDryThePilotIsOneRoundBelowThreeDollars(t *testing.T) {
	program, out, p := fakeProgram(t), t.TempDir(), planned(t)
	size := p.Sizes["pilot"]
	r := recorder(t, p, program, out, played(t, p, size.Tasks[0], dear(p, 0.95, 8), 0, rightly), size)
	rec, err := r.Record(t.Context())
	total := 0.0
	for _, row := range rec.Sessions {
		total += row.ChargedUSD
	}
	if err != nil || len(rec.Sessions) != 3 || total > size.MaxTotalUSD {
		t.Fatalf("%d sessions for $%.2f: %v", len(rec.Sessions), total, err)
	}
}

func TestDryAStoppedRecordingGoesOn(t *testing.T) {
	program, out, p := fakeProgram(t), t.TempDir(), planned(t)
	id := p.Sizes[size].Tasks[0]
	one := session.Size{Runs: 1, Tasks: []string{id}, MaxTotalUSD: 28}
	script := played(t, p, id, fakemodel.Usage{Input: 9, Output: 40}, 4000, rightly)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	r := recorder(t, p, program, out, script, one)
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
	r = recorder(t, planned(t), program, out, script, one)
	if rec, err = r.Record(t.Context()); err != nil || len(rec.Comparable()) != 3 {
		t.Fatalf("%v: %d sessions can be compared, %s", err, len(rec.Comparable()), r.Log)
	}
}
