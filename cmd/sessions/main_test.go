package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

func TestNothingStartsWithoutAClearYes(t *testing.T) {
	started := 0
	engine := func(context.Context, sandbox.Box, string, func(time.Duration, []byte)) (int, error) {
		started++
		return 0, nil
	}
	for args, want := range map[string]string{
		"record":                                 "add --yes",
		"record --size first":                    "add --yes",
		"record --size huge --yes":               "no size",
		"record --licence --api-key --yes":       "choose one sign-in",
		"record --yes --model claude-sonnet-5-5": "no model",
		"record --yes extra":                     "help requested",
		"record --yes --processors 0,1":          "need 12",
		"record --yes --processors-each 3":       "one or two",
		"record --yes --judge never":             "now or later",
		"sizes --yes":                            "",
		"look --out /nowhere":                    "nothing is recorded in /nowhere",
		"publish --out /nowhere":                 "nothing is recorded in /nowhere",
		"look --size huge":                       "no size",
		"look --withdrawn":                       "no job is in withdrawn",
		"join":                                   "the folder of each recording",
		"join --from /nowhere --out /nowhere/a":  "no such file",
		"record --yes --withdrawn":               "is for judge, look and publish",
		"look --as mine":                         "--as is for publish",
		"":                                       "help requested",
		"record --yes --plan sessions/no.toml":   "no such file",
	} {
		var out bytes.Buffer
		err := run(t.Context(), strings.Fields(args), &out, engine)
		if (err == nil) != (want == "") || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("%q gave %v, want %q", args, err, want)
		}
	}
	if started != 0 {
		t.Errorf("%d containers started", started)
	}
}

func TestNoTwoPlansShareTheFolderOfARecording(t *testing.T) {
	for plan, want := range map[string]string{
		"/bench/sessions/plan.toml":           "plan",
		"/bench/sessions/reading.toml":        "reading",
		"/bench/sessions/my-plan/plan.toml":   "my-plan",
		"/bench/sessions/skills/a/plan.toml":  "a",
		"/bench/sessions/skills/a/other.toml": "other",
		"/elsewhere/sessions/plan.toml":       "sessions",
	} {
		if got := (&options{plan: plan}).name("/bench"); got != want {
			t.Errorf("a recording of %s is called %s, not %s", plan, got, want)
		}
	}
}

func TestEachSessionGetsAPlaceOfItsOwn(t *testing.T) {
	defer func() {
		if err := sandbox.Pin("", 2); err != nil {
			t.Error(err)
		}
	}()
	var out bytes.Buffer
	o := options{cpus: "0,1", each: 1}
	if places, err := o.place(2, &out); err != nil || fmt.Sprint(places) != "[[0] [1]]" {
		t.Errorf("one processor for each: %v %v", places, err)
	}
	o = options{cpus: "1,0", each: 2}
	if places, err := o.place(1, &out); err != nil || fmt.Sprint(places) != "[[1 0]]" {
		t.Errorf("two processors for each: %v %v", places, err)
	}
	o = options{each: 1}
	if places, err := o.place(100_000, &out); err != nil || places != nil || !strings.Contains(out.String(), "most times will be left out") {
		t.Errorf("too many sides for this computer: %v %v %q", places, err, out.String())
	}
}

func TestARecordingNamesTheVersionOfThisRepository(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) string {
		out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", root, "-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v", out, err)
		}
		return strings.TrimSpace(string(out))
	}
	if name := version(t.Context(), root); name != "" {
		t.Errorf("a folder without a commit is called %q", name)
	}
	git("init", "-q")
	if err := os.MkdirAll(filepath.Join(root, "sessions"), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sessions/plan.toml", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("a"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", "sessions")
	git("commit", "-q", "-m", "one")
	if name := version(t.Context(), root); name != git("rev-parse", "HEAD") {
		t.Errorf("a clean version is called %q", name)
	}
	if err := os.WriteFile(filepath.Join(root, "sessions/plan.toml"), []byte("b"), 0o600); err != nil {
		t.Fatal(err)
	}
	if name := version(t.Context(), root); name != git("rev-parse", "HEAD")+"+" {
		t.Errorf("a changed version is called %q", name)
	}
	git("add", "sessions")
	if name := version(t.Context(), root); name != "tree "+git("write-tree") {
		t.Errorf("a version with all of its changes staged is called %q", name)
	}
}

func TestThePlanOfAnEarlierCommitIsReadFromThatCommit(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		if out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", root, "-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", out, err)
		}
	}
	plan, err := os.ReadFile("../../sessions/plan.toml")
	if err != nil {
		t.Fatal(err)
	}
	plan = regexp.MustCompile(`(?s)\nlater = \[.*?\n\]|\ntasks = \["[^\n]*|\n\[(order|sizes\.\w+\.runs_of)\]\n([^\n]+\n)+`).ReplaceAll(plan, nil)
	job := func(prompt string) {
		text := "id = \"understand-one\"\ngroup = \"understand\"\norigin = \"ours\"\nprompt = \"" + prompt + "\"\n[checks]\nworks = [\"job\"]\n"
		if err := errors.Join(os.MkdirAll(filepath.Join(root, "sessions/tasks/understand-one"), 0o750), os.WriteFile(filepath.Join(root, "sessions/tasks/understand-one/task.toml"), []byte(text), 0o600), os.WriteFile(filepath.Join(root, "sessions/plan.toml"), plan, 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	job("first")
	git("add", "sessions")
	git("commit", "-q", "-m", "one")
	job("second")
	dir := t.TempDir()
	o := options{plan: filepath.Join(root, "sessions/plan.toml"), recorded: "main"}
	old, err := planAt(t.Context(), root, dir, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(old.Queue) != 1 || old.Queue[0].Prompt != "first" || !strings.HasPrefix(old.Dir, dir) {
		t.Errorf("the plan in %s has %+v", old.Dir, old.Queue)
	}
	for _, bad := range []options{{plan: o.plan, recorded: "gone"}, {plan: filepath.Join(t.TempDir(), "plan.toml"), recorded: "main"}} {
		if _, err := planAt(t.Context(), root, t.TempDir(), bad); err == nil {
			t.Errorf("a plan was found for %+v", bad)
		}
	}
}

func TestThePlanOfASkillComesFromAnEarlierCommitWithTheLibThatAllPlansShare(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", out, err)
		}
	}
	skill := filepath.Join(root, "sessions", "skills", "unslop")
	if err := os.CopyFS(filepath.Join(root, "sessions", "lib"), os.DirFS("../../sessions/lib")); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(skill, os.DirFS("../../sessions/skills/unslop")); err != nil {
		t.Fatal(err)
	}
	git("init", "-q", "-b", "main")
	git("add", "sessions")
	git("-c", "user.name=a", "-c", "user.email=a@example.com", "commit", "-q", "-m", "one")
	old, err := planAt(t.Context(), root, t.TempDir(), options{plan: filepath.Join(skill, "plan.toml"), recorded: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(old.Dir, old.Lib)); err != nil {
		t.Errorf("the lib of the earlier plan is not there: %v", err)
	}
}

func TestAJudgeSaysHowManyPricesChanged(t *testing.T) {
	var out bytes.Buffer
	if err := said(session.Judgement{Judged: 1, Repriced: 6}, &out); err != nil || !strings.Contains(out.String(), "6 sessions have another one now") {
		t.Errorf("%s%v", out.String(), err)
	}
}

func TestTheSizesSayWhatTheyCostAndWhatIsUnknown(t *testing.T) {
	var out bytes.Buffer
	if err := run(t.Context(), []string{"sizes"}, &out, nil); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, part := range []string{"pilot", "first", "normal", "at list price", "No one knows yet"} {
		if !strings.Contains(text, part) {
			t.Errorf("%q is missing in\n%s", part, text)
		}
	}
}
