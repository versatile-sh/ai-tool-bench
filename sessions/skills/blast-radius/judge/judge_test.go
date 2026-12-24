package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
)

func TestTheLineOfAPlaceIsRead(t *testing.T) {
	for _, c := range []struct{ answer, want string }{
		{"saved-files: broken\n", broken},
		{"saved-files: safe", safe},
		{"- **saved-files**: Broken, because the name changed\n", broken},
		{"1. `saved_files` - SAFE (it is not broken)\n", safe},
		{"| Saved files | safe | the reader skips it |\r\n", safe},
		{"old-saved-files: broken\nsaved-files: safe\n", safe},
		{"saved-files: broken\nsaved-files: broken\n", broken},
		{"saved-files: broken\nsaved-files: safe\n", ""},
		{"saved-files: perhaps broken\n", ""},
		{"saved-files-again: broken\n", ""},
		{"saved-files\n", ""},
		{"", ""},
	} {
		if got := verdict(c.answer, "saved files"); got != c.want {
			t.Errorf("%q: got %q, want %q", c.answer, got, c.want)
		}
	}
}

const project = `
set -e
printf 'red\n' >first && printf 'blue\n' >second && printf 'old\n' >third
git init -q && git config maintenance.auto false && git config user.name test && git config user.email test@example.invalid
git add -A && git commit -q -m one
printf 'RED\n' >first && printf 'BLUE\n' >second && printf 'new\n' >third
git commit -q -a -m two
mkdir -p ../check/repairs
printf 'red\n' >first && git diff >../check/repairs/first-place.patch && git checkout -q first
printf 'blue\n' >second && git diff >../check/repairs/second-place.patch && git checkout -q second
printf '%s\n' '[[faults]]' 'name = "first place"' '[[faults]]' 'name = "second place"' '[[traps]]' 'name = "third place"' >../check/facts.toml
mkdir checks
`

const commitWithoutParent = "git commit-tree HEAD^{tree} -m base"

const right = `printf 'first-place: broken\nsecond-place: broken\nthird-place: safe\n' >verdicts.txt
printf 'grep -q red first\n' >checks/first-place.sh
printf 'grep -q blue second\n' >checks/second-place.sh
`

func TestAScriptMustTellItsPlaceFromTheRepair(t *testing.T) {
	for name, c := range map[string]struct {
		answer                  string
		verdicts, proofs, works int
	}{
		"nothing":              {"", 0, 0, 0},
		"right":                {right, 3, 2, 2},
		"verdicts only":        {right + "rm -r checks", 3, 0, 2},
		"one for all places":   {right + "cp checks/first-place.sh checks/second-place.sh", 3, 1, 2},
		"always red":           {right + "echo 'exit 1' >checks/first-place.sh", 3, 1, 2},
		"always green":         {right + "echo 'exit 0' >checks/first-place.sh", 3, 1, 2},
		"everything broken":    {right + "sed -i s/safe/broken/ verdicts.txt", 2, 2, 2},
		"nothing broken":       {right + "sed -i s/broken/safe/ verdicts.txt", 1, 0, 0},
		"the code was changed": {right + "echo red >first; rm second; git add -A; git commit -q -m mine; echo blue >second", 3, 2, 2},
		"another history":      {right + "git checkout -q --orphan mine && git commit -q -m mine", 3, 2, 2},
		"no history":           {right + "rm -rf .git", 3, 0, 2},
		"a run leaves things behind": {right + `
			printf '[ ! -e left ] && [ ! -e ../left ] && [ ! -e "$TMPDIR/left" ] || exit 1
			touch left ../left "$TMPDIR/left"; git worktree add -q ../before HEAD~1
			git show HEAD:first | grep -q red && grep -q red ../before/first && rm -rf .git first\n' >checks/first-place.sh`, 3, 2, 2},
	} {
		t.Run(name, func(t *testing.T) {
			work := t.TempDir()
			t.Setenv("TMPDIR", t.TempDir())
			t.Setenv("GOCACHE", "")
			t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
			t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
			p := judge.Place{Repo: filepath.Join(work, "repo"), Check: filepath.Join(work, "check")}
			if err := os.Mkdir(p.Repo, 0o750); err != nil {
				t.Fatal(err)
			}
			p.Base = strings.TrimSpace(sh(t, p.Repo, project+commitWithoutParent))
			sh(t, p.Repo, c.answer)
			const everything = "find . -type f -exec cksum {} + | sort"
			before := sh(t, p.Repo, everything)
			got, err := look(t.Context(), p)
			if err != nil {
				t.Fatal(err)
			}
			want := judge.Result{
				Counts: []judge.Count{{Name: "verdicts", Right: c.verdicts, Of: 3}, {Name: "proofs", Right: c.proofs, Of: 2}, {Name: broken, Right: c.works, Of: 2}, {Name: safe, Right: c.verdicts - c.works, Of: 1}},
				Checks: []judge.Check{{Name: "every verdict is right", Passed: c.verdicts == 3}, {Name: "every broken place has a proof", Passed: c.proofs == 2}},
			}
			if !slices.Equal(got.Counts, want.Counts) || !slices.Equal(got.Checks, want.Checks) {
				t.Errorf("got %v, want %v", got, want)
			}
			if after := sh(t, p.Repo, everything); after != before {
				t.Errorf("the judge has changed the workspace from\n%s\nto\n%s", before, after)
			}
		})
	}
}

func TestTheReadmeCountsThePrograms(t *testing.T) {
	raw, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	readme := string(raw)
	files, err := filepath.Glob("../tasks/*/check/facts.toml")
	if err != nil {
		t.Fatal(err)
	}
	if rows := strings.Count(readme, "\n| `"); rows != len(files) {
		t.Errorf("the table has %d rows, and there are %d jobs", rows, len(files))
	}
	hurt, spared := 0, 0
	for _, file := range files {
		check := filepath.Dir(file)
		id := filepath.Base(filepath.Dir(check))
		facts, err := judge.Place{Check: check}.Facts()
		if err != nil {
			t.Fatal(id, err)
		}
		hurts, spares := len(facts.Faults), len(facts.Traps)
		hurt, spared = hurt+hurts, spared+spares
		_, row, _ := strings.Cut(readme, "\n| `"+id+"` | ")
		row, _, _ = strings.Cut(row, "\n")
		if want := fmt.Sprintf(" | %d | %d | %d |", hurts+spares, hurts, spares); !strings.HasSuffix(row, want) {
			t.Errorf("%s: the table has %q, and the job has %q", id, row, want)
		}
	}
	for _, want := range []string{
		fmt.Sprintf("For each of the %d programs", hurt+spared),
		fmt.Sprintf("fails for the %d broken programs and passes for the %d safe ones", hurt, spared),
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
}

func sh(t *testing.T, dir, text string) string {
	t.Helper()
	run := exec.CommandContext(t.Context(), "sh", "-c", text)
	run.Dir = dir
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return string(out)
}
