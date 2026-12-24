package session

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestTheWorkOfEverySessionIsPublishedBesideItsRow(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	rows := []Row{
		{Task: "a", Arm: "tool", Run: 1, Attempt: 1}, {Task: "b", Arm: "tool", Run: 1, Attempt: 1}, {Task: "c", Arm: "tool", Run: 1, Attempt: 1},
	}
	for i, work := range []struct{ changes, check string }{
		{"+one line\n", "PASS builds\nerror in line 3\nFAIL right answer\n"},
		{"", "PASS right answer\n"},
		{"+author = someone@host.org\n", "PASS right answer\n"},
	} {
		row := &rows[i]
		row.Diff, row.CheckOutput = row.folder()+"/"+changesFile, row.folder()+"/check.txt"
		store(t, from, row.Diff, work.changes)
		store(t, from, row.CheckOutput, work.check)
	}
	if err := publishWork(from, to, rows); err != nil {
		t.Fatal(err)
	}
	if text, err := os.ReadFile(filepath.Join(to, "proof/a/tool/1.1/changes.diff")); err != nil || string(text) != "+one line\n" {
		t.Errorf("the changes of the first job: %q, %v", text, err)
	}
	if text, err := os.ReadFile(filepath.Join(to, "proof/a/tool/1.1/check.txt")); err != nil || len(text) == 0 {
		t.Errorf("the check of the first job: %q, %v", text, err)
	}
	if b := rows[1]; !b.Unchanged || b.Diff != "" || b.CheckOutput != "" || b.WorkWithheld != "" {
		t.Errorf("a session that changed nothing: %+v", b)
	}
	if c := rows[2]; c.Diff != "" || c.Unchanged || c.WorkWithheld != result.NamesPerson {
		t.Errorf("changes with the address of a person: %+v", c)
	}
	for _, name := range []string{"b", "c"} {
		if _, err := os.Stat(filepath.Join(to, "proof", name)); !os.IsNotExist(err) {
			t.Errorf("the job %s has published files: %v", name, err)
		}
	}
}

func TestAFolderThatAToolFillsIsNamedAndTheWorkCanStillBeApplied(t *testing.T) {
	added := func(name, line string, lines int) string {
		return fmt.Sprintf("diff --git a/%s b/%s\nnew file mode 100644\n--- /dev/null\n+++ b/%s\n@@ -0,0 +1,%d @@\n%s", name, name, name, lines, strings.Repeat("+"+line+"\n", lines))
	}
	work := added("shop/order.go", "package shop", 1) + added("notes.md", "a note", 2)
	made := added("map/a.json", "diff --git a/none b/none", 1) + added("map/deep/b.json", strings.Repeat("x", 100), 1000)
	if small := added("map/a.json", "{}", 1) + work; shortened(small) != small {
		t.Error("a short change is not published as it is")
	}
	if long := added("shop.txt", strings.Repeat("x", 100), 1000); shortened(long) != long {
		t.Error("a long file outside of a folder is left out")
	}
	got := shortened(made + work)
	first, rest, _ := strings.Cut(got, "\n")
	if want := fmt.Sprintf("Left out: 2 new files in map/, %d bytes of this change, SHA-256 ", len(made)); !strings.HasPrefix(first, want) || rest != work {
		t.Errorf("published:\n%.300s", got)
	}
	repo := t.TempDir()
	store(t, repo, "change", got)
	for _, args := range [][]string{{"init", "-q"}, {"apply", "change"}} {
		if said, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, said)
		}
	}
	if text, err := os.ReadFile(filepath.Join(repo, "shop/order.go")); err != nil || string(text) != "package shop\n" {
		t.Errorf("after the patch: %q, %v", text, err)
	}
}

func TestAPublishedRecordingCanBeJudgedAgain(t *testing.T) {
	r, before := recordedJob(t, newStage())
	raw, err := os.ReadFile(r.file())
	if err != nil {
		t.Fatal(err)
	}
	var rec Recording
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	public := t.TempDir()
	if err := publishWork(r.Out, public, rec.Sessions); err != nil {
		t.Fatal(err)
	}
	if raw, err = result.JSON(&rec); err != nil {
		t.Fatal(err)
	}
	store(t, public, RecordingFile, string(raw))
	j := judging(r, before)
	j.Out, j.Compare = public, true
	if out, err := j.Judge(t.Context()); err != nil || out.Judged != len(rec.Sessions) || out.Changed != 0 || len(out.Problems) != 0 {
		t.Errorf("%+v, %v", out, err)
	}
	if after, err := os.ReadFile(filepath.Join(public, RecordingFile)); err != nil || string(after) != string(raw) {
		t.Errorf("judging changed the published file: %v", err)
	}
}
