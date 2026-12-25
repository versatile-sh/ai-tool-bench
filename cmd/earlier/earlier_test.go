package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	good   = "Div, DivRound, QuoRem and Mod panic."
	change = "diff --git a/decimal.go b/decimal.go\n+func (d Decimal) TryDiv(d2 Decimal) (Decimal, error) {\n"
	usual  = "claude-sonnet-5-6"
)

type stage struct {
	answers []string
	model   string
	files   map[string]string
	more    string
	broken  bool
	talks   int
	boxes   []sandbox.Box
}

func newStage(answers ...string) *stage {
	return &stage{answers: answers, model: usual, files: map[string]string{
		"old/project/a.jsonl": "{}\n", "old/changes.patch": change, "old/memory/MEMORY.md": "- a note\n", "changed": "decimal.go\n", "strayed": "",
	}}
}

func (s *stage) run(_ context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
	s.boxes = append(s.boxes, box)
	say := func(format string, args ...any) { line(0, fmt.Appendf(nil, format, args...)) }
	switch {
	case strings.Contains(command, "/tmp/install.log") && s.broken:
		say("log the server was never ready")
		return 1, nil
	case strings.Contains(command, "/tmp/install.log"):
		say("agent 2.1.357 (Claude Code)")
		say("arm ai-memory 3.8.1")
	case command == talk:
		return s.talk(box, say)
	}
	return 0, nil
}

func (s *stage) talk(box sandbox.Box, say func(string, ...any)) (int, error) {
	answer := s.answers[min(s.talks, len(s.answers)-1)]
	s.talks++
	for name, text := range s.files {
		path := filepath.Join(box.Work, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o750), os.WriteFile(path, []byte(text), 0o600)); err != nil {
			return 1, err
		}
	}
	turn := func(text string, cost float64) {
		say(`{"type":"stream_event","event":{"type":"message_start","message":{"id":"m","model":%q}}}`, s.model)
		say(`{"type":"assistant","message":{"id":"m","model":%q,"content":[{"type":"text","text":%q}]}}`, s.model, text)
		say(`{"type":"result","subtype":"success","total_cost_usd":%g}`, cost)
	}
	person, asked := bufio.NewScanner(box.Stdin), 0
	for person.Scan() {
		if asked++; s.more != "" {
			say("%s", s.more)
		}
		turn(answer, []float64{0.1, 0.2, 0.3}[asked-1])
	}
	say(noteLine)
	turn("I will remember it.", 0.02)
	return 0, nil
}

func lookup(string) (string, bool) { return marker, true }

func prepare(t *testing.T, s *stage) (*recorder, *kitchen) {
	t.Helper()
	k := open(t)
	k.edit(t, "reach = [\"api.anthropic.com:443\"]\n", "")
	empty := t.TempDir()
	fetch := func(context.Context, string, result.Input) (string, error) { return empty, nil }
	return &recorder{engine: s.run, fetch: fetch, lookup: lookup, aside: t.TempDir()}, k
}

func (k *kitchen) old(t *testing.T, id string) map[string][]byte {
	t.Helper()
	files, err := earlier.Files(filepath.Join(filepath.Dir(k.plan), "tasks", id, earlier.Folder))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return files
}

func about(t *testing.T, files map[string][]byte) (out earlier.About) {
	t.Helper()
	if err := json.Unmarshal(files[earlier.Kept], &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestNoTalkStartsWithoutAYes(t *testing.T) {
	s, log := newStage(good), &bytes.Buffer{}
	r, k := prepare(t, s)
	err := run(t.Context(), []string{"-plan", k.plan}, log, r)
	if err == nil || !strings.Contains(err.Error(), "nothing was started") || len(s.boxes) > 0 || !strings.Contains(log.String(), "13 of 13 jobs wait for their earlier talk. One talk may cost $3.00 at most") {
		t.Errorf("%v after %d containers:\n%s", err, len(s.boxes), log)
	}
}

func TestNoTalkStartsOnProcessorsThatNobodyNamedRight(t *testing.T) {
	s := newStage(good)
	r, k := prepare(t, s)
	err := run(t.Context(), []string{"-plan", k.plan, "-yes", "-processors", "0,first"}, &bytes.Buffer{}, r)
	if err == nil || !strings.Contains(err.Error(), "no list of different processors") || len(s.boxes) > 0 {
		t.Errorf("%v after %d containers", err, len(s.boxes))
	}
}

func TestATalkWithoutWhatTheJobNeedsIsRecordedAgain(t *testing.T) {
	s, log := newStage("Div and DivRound and QuoRem.", good), &bytes.Buffer{}
	r, k := prepare(t, s)
	if err := run(t.Context(), []string{"-plan", k.plan, "-job", job, "-yes"}, log, r); err != nil {
		t.Fatalf("%v\n%s", err, log)
	}
	files := k.old(t, job)
	said := about(t, files)
	if !slices.Equal(said.Before, []string{`answer 3 does not name "Mod"`}) || said.TalkUSD != 0.3 || said.NoteUSD != 0.02 || said.Model != usual || len(said.Asked) != 64 {
		t.Errorf("about.json says %+v", said)
	}
	if string(files[earlier.Changed]) != change || string(files[earlier.Memory+"/MEMORY.md"]) != "- a note\n" || r.spent < 0.63 || r.spent > 0.65 {
		t.Errorf("$%.2f gave %q", r.spent, files)
	}
	if err := run(t.Context(), []string{"-plan", k.plan, "-job", job, "-yes"}, log, r); err != nil || s.talks != 2 {
		t.Errorf("a job with its talk is recorded again: %d talks, %v", s.talks, err)
	}
	for _, box := range s.boxes {
		if talks := box.Env["TALK"] != "" && box.Inputs[earlier.Folder] == ""; talks != box.Network || talks != (len(box.PassEnv) > 0) {
			t.Errorf("a container with %v has the network: %t, the sign-in: %v", box.Env, box.Network, box.PassEnv)
		}
	}
}

func TestATalkFromWhichNoSideCanStartIsNeverPaidForTwice(t *testing.T) {
	s, log := newStage(good), &bytes.Buffer{}
	r, k := prepare(t, s)
	s.broken = true
	args := []string{"-plan", k.plan, "-job", job, "-yes"}
	s.files["changed"], s.files["old/changes.patch"] = "", ""
	err := run(t.Context(), args, log, r)
	if err == nil || !strings.Contains(err.Error(), "none of 3 talks") || s.talks != mostTries {
		t.Fatalf("%d talks and %v", s.talks, err)
	}
	s.files["changed"], s.files["old/changes.patch"] = "decimal.go\n", change
	err = run(t.Context(), args, log, r)
	if err == nil || !strings.Contains(err.Error(), "the server was never ready") || len(k.old(t, job)) > 0 || s.talks != mostTries+1 {
		t.Fatalf("%d talks, %v, %v", s.talks, k.old(t, job), err)
	}
	s.broken = false
	if err := run(t.Context(), args, log, r); err != nil || s.talks != mostTries+1 || string(k.old(t, job)[earlier.Changed]) != change {
		t.Errorf("%d talks, and then %v", s.talks, err)
	}
}

func TestATalkEndsWhenItCostsWhatNobodyAgreedTo(t *testing.T) {
	for name, change := range map[string]struct {
		change func(*stage)
		args   []string
		says   string
		talks  int
	}{
		"another model":   {func(s *stage) { s.model = "claude-opus-5-6" }, nil, "claude-opus-5-6 answered, and claude-sonnet-5-6 was asked for", 1},
		"paid use":        {func(s *stage) { s.more = `{"type":"rate_limit_event","rate_limit_info":{"isUsingOverage":true}}` }, nil, "the account pays extra", 1},
		"the limit":       {func(*stage) {}, []string{"-max-usd", "0.3"}, "$0.32 are used, which is the limit of --max-usd", 1},
		"a secret inside": {func(s *stage) { s.files["old/project/a.jsonl"] = marker }, nil, "holds the value of a secret variable", 1},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStage(good)
			change.change(s)
			r, k := prepare(t, s)
			err := run(t.Context(), append([]string{"-plan", k.plan, "-job", job, "-job", "said-plain-link", "-yes"}, change.args...), &bytes.Buffer{}, r)
			if err == nil || !strings.Contains(err.Error(), change.says) || strings.Contains(err.Error(), marker) || s.talks != change.talks {
				t.Errorf("%d talks and then: %v", s.talks, err)
			}
		})
	}
}

func TestATalkCountsOnlyWithWhatTheJobNeeds(t *testing.T) {
	t.Parallel()
	want := &earlier.Talk{Place: 2, Found: []string{"router.go"}, Changes: []string{"*.go"}, Wrote: []string{"TryDiv("}, Asked: make([]earlier.Asked, earlier.Requests)}
	right := func() (heard, []string, []string) {
		return heard{said: []earlier.Exchange{{Answered: "a"}, {Answered: "it is in router.go"}, {Answered: "c"}}, files: map[string][]byte{earlier.Changed: []byte("+TryDiv(")}}, []string{"decimal.go"}, nil
	}
	for says, change := range map[string]func(*heard, *[]string, *[]string){
		"":                               func(*heard, *[]string, *[]string) {},
		"2 of 3 requests have an answer": func(h *heard, _, _ *[]string) { h.said = h.said[:2] },
		`answer 2 does not name "router.go"`: func(h *heard, _, _ *[]string) {
			h.said = []earlier.Exchange{{Answered: "it is in router.go"}, {Answered: "b"}, {Answered: "it is in router.go"}}
		},
		"it changed docs/a.go":        func(_ *heard, changed, _ *[]string) { *changed = append(*changed, "docs/a.go") },
		`it did not write "TryDiv("`:  func(h *heard, _, _ *[]string) { h.files[earlier.Changed] = nil },
		"the note stands in the proj": func(_ *heard, _, strayed *[]string) { *strayed = []string{"CLAUDE.md"} },
	} {
		h, changed, strayed := right()
		change(&h, &changed, &strayed)
		if got := h.fits(want, changed, strayed); (says == "") != (got == "") || !strings.HasPrefix(got, says) {
			t.Errorf("it says %q, want %q", got, says)
		}
	}
}

var _ session.Engine = (&stage{}).run
