package outside

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	set = `plan = "plan.toml"
date = "2026-12-24"
written = 5
left_out = 1
writers = ["one"]
told = "nothing"
second_reader = "another"
[[judged]]
commit = "abc"
faults = ["fix/b", "fix/d"]
skipped = ["fix/c"]
`
	answers = `[[answer]]
id = "a"
style = "full"
right = true
text = "140 bytes"
[[answer]]
id = "b"
style = "full"
right = true
text = "140, not 100"
[[answer]]
id = "c"
style = "clipped"
text = "100"
[[answer]]
id = "d"
style = "clipped"
names_fact = true
text = "140 characters"
`
)

func written(t *testing.T, set, answers string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{setFile: set, "fix.toml": answers} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestARoundIsCountedFromItsFaults(t *testing.T) {
	s, err := Load(written(t, set, answers))
	if err != nil {
		t.Fatal(err)
	}
	got := s.Count(s.Judged[0])
	if len(got) != 2 || got["right full"] != (Tally{2, 1, 0}) || got["named clipped"] != (Tally{1, 1, 0}) {
		t.Errorf("%v", got)
	}
}

func TestASetThatHidesSomethingIsRefused(t *testing.T) {
	for name, change := range map[string][2]string{
		"a lost answer":         {"left_out = 1", "left_out = 0"},
		"no second reader":      {`second_reader = "another"`, `second_reader = ""`},
		"an unknown fault":      {"fix/b", "fix/z"},
		"an unknown style":      {`style = "clipped"`, `style = "short"`},
		"the same name twice":   {`id = "c"`, `id = "a"`},
		"an unknown field":      {`id = "a"`, "id = \"a\"\nsure = true"},
		"a mark on a right one": {`id = "a"`, "id = \"a\"\nnames_fact = true"},
	} {
		both := strings.Replace(set+"\x00"+answers, change[0], change[1], 1)
		head, body, _ := strings.Cut(both, "\x00")
		if _, err := Load(written(t, head, body)); err == nil {
			t.Errorf("%s passes", name)
		}
	}
}

func TestSumsBelongToTheirText(t *testing.T) {
	if !Same([]byte("a"), "ca978112ca1b") || Same([]byte("b"), "ca978112ca1b") || !Same([]byte("b"), "") {
		t.Error("a sum fits to another text")
	}
}

func TestAChangeNeedsItsPatchAndIsCountedApart(t *testing.T) {
	head := strings.NewReplacer("written = 5", "written = 3", `faults = ["fix/b", "fix/d"]`, `faults = ["fix/f"]`, `skipped = ["fix/c"]`, `unclear = ["fix/e"]`).Replace(set)
	dir := written(t, head, "[[change]]\nid = \"e\"\nright = true\n[[change]]\nid = \"f\"\n")
	if _, err := Load(dir); err == nil {
		t.Error("changes without a patch are accepted")
	}
	if err := os.Mkdir(filepath.Join(dir, "fix"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"e", "f"} {
		if err := os.WriteFile(filepath.Join(dir, "fix", id+".patch"), []byte("diff"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Count(s.Judged[0]); len(got) != 2 || got["right change"] != (Tally{1, 0, 1}) || got["wrong change"] != (Tally{1, 1, 0}) {
		t.Errorf("%v", got)
	}
	if got := s.Jobs["fix"].Unclear().Answer; len(got) != 0 {
		t.Errorf("a reader gets %v", got)
	}
	if got, err := s.Jobs["fix"].Finished(); err != nil || len(got.Answer) != 2 || got.Answer[0].Kind() != "right change" || got.Answer[1].Kind() != "wrong change" || got.Answer[1].Text != "diff" {
		t.Errorf("a reader of finished changes gets %+v %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fix", "e.shown"), []byte("a.go, line 1\n+ new\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err = Load(dir); err != nil {
		t.Fatal(err)
	}
	if got := s.Jobs["fix"].Unclear().Answer; len(got) != 1 || got[0].ID != "e" || !got[0].Right || got[0].Kind() != "right change" || got[0].Text != "a.go, line 1\n+ new" {
		t.Errorf("a reader gets %+v", got)
	}
}

func TestAChangeCanBeAPatchForAnotherOne(t *testing.T) {
	patches := func(e, f string) (Job, error) {
		dir := written(t, strings.NewReplacer("written = 5", "written = 3").Replace(set[:strings.Index(set, "[[judged]]")]),
			"[[change]]\nid = \"e\"\nright = true\nafter = \""+e+"\"\n[[change]]\nid = \"f\"\nafter = \""+f+"\"\n")
		if err := os.Mkdir(filepath.Join(dir, "fix"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"e", "f"} {
			if err := os.WriteFile(filepath.Join(dir, "fix", id+".patch"), []byte("diff"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		s, err := Load(dir)
		return s.Jobs["fix"], err
	}
	job, err := patches("", "e")
	if err != nil || len(job.Change[0].Patches) != 1 || len(job.Change[1].Patches) != 2 || filepath.Base(job.Change[1].Patches[0]) != "e.patch" || filepath.Base(job.Change[1].Patches[1]) != "f.patch" {
		t.Errorf("%v %+v", err, job.Change)
	}
	if got, err := job.Finished(); err == nil {
		t.Errorf("a reader gets one of two patches: %+v", got)
	}
	for _, after := range [][2]string{{"", "g"}, {"", "f"}, {"f", "e"}} {
		if _, err := patches(after[0], after[1]); err == nil {
			t.Errorf("a patch for %q is accepted", after)
		}
	}
}
