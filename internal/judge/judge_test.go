package judge

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestBeforeIsTheStateBeforeTheAgentAlsoAfterACommit(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		command := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	commit := func(file, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		git("add", "-A")
		git("commit", "-qm", text)
	}
	git("init", "-q")
	commit("a.txt", "old")
	commit("b c.txt", "beside it")
	if got, err := (Place{Repo: dir}).Before(t.Context(), "a.txt"); err != nil || string(got) != "old" {
		t.Errorf("without BASE: %q, %v", got, err)
	}
	if got, err := (Place{Repo: dir}).Changed(t.Context()); err != nil || !slices.Equal(got, []string{"b c.txt"}) {
		t.Errorf("the change touches %q, %v", got, err)
	}
	base := git("rev-parse", "HEAD")
	commit("a.txt", "new")
	if got, err := (Place{Repo: dir, Base: base}).Before(t.Context(), "a.txt"); err != nil || string(got) != "old" {
		t.Errorf("after a commit: %q, %v", got, err)
	}
	if got, err := (Place{Repo: dir, Base: base}).Changed(t.Context()); err != nil || !slices.Equal(got, []string{"b c.txt"}) {
		t.Errorf("after a commit the change touches %q, %v", got, err)
	}
}

func TestPrintRefusesWhatNobodyCanRead(t *testing.T) {
	var out strings.Builder
	whole := Result{Counts: []Count{{"found", 2, 6}}, Checks: []Check{{"every fault is named", false}, {"no false alarm", true}}}
	if err := Print(&out, whole); err != nil || out.String() != "COUNT found 2 6\nFAIL every fault is named\nPASS no false alarm\n" {
		t.Errorf("got %q, %v", out.String(), err)
	}
	if got := Verdicts([]byte(out.String())); !reflect.DeepEqual(got, map[string]bool{"every fault is named": false, "no false alarm": true}) {
		t.Errorf("read again as %v", got)
	}
	for _, c := range []Count{{"found", 7, 6}, {"found", -1, 6}, {"", 1, 2}, {"two words", 1, 2}} {
		if Print(&out, Result{Counts: []Count{c}}) == nil {
			t.Errorf("%+v is accepted", c)
		}
	}
	for _, name := range []string{"", "one\nPASS two"} {
		if Print(&out, Result{Checks: []Check{{Name: name}}}) == nil {
			t.Errorf("the check %q is accepted", name)
		}
	}
}
