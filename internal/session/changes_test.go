package session

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const workOfAnAgent = `set -e
cd /work/repo
printf 'two\n' >a.txt
printf 'no end of line' >new.txt
printf 'new();' >lib.min.js
head -c 3000 /dev/urandom >program
chmod 755 program
ln -s a.txt link
rm gone.txt
mkdir out
echo built >out/all.js
echo said >run.log
`

func TestTheStoredChangesRebuildTheFinishedWork(t *testing.T) {
	if testing.Short() {
		t.Skip("needs containers")
	}
	if err := sandbox.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	p := &Plan{CheckCommand: "true", Dir: t.TempDir()}
	source := t.TempDir()
	for name, text := range map[string]string{
		"a.txt": "one\n", "gone.txt": "gone\n", "lib.min.js": "old();", ".gitattributes": "*.min.js binary\n", ".gitignore": "*.log\nout/\n",
	} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	start := func(command string) string {
		dir := t.TempDir()
		if err := p.Workspace(t.Context(), Containers, nil, source, dir); err != nil {
			t.Fatal(err)
		}
		if err := must(Containers(t.Context(), sandbox.Box{Work: dir}, command, func(time.Duration, []byte) {})); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	finished := start(workOfAnAgent)
	done, err := p.Check(t.Context(), Containers, map[string]string{}, Task{ID: "job"}, finished)
	if err != nil {
		t.Fatal(err)
	}
	if done.Cut || !slices.Equal(done.Ignored, []string{"out/", "run.log"}) {
		t.Errorf("cut %t, ignored %q", done.Cut, done.Ignored)
	}
	if done.Diff = append(done.Diff, make([]byte, mostChanges)...); os.WriteFile(filepath.Join(finished, "out", "diff"), done.Diff, 0o600) != nil {
		t.Fatal("a longer diff could not be written")
	}
	if long, err := readCheck(Task{}, finished); err != nil || !long.Cut || len(long.Diff) != mostOutput {
		t.Errorf("changes that are too long: cut %t, %d bytes, %v", long.Cut, len(long.Diff), err)
	}
	done.Diff = done.Diff[:len(done.Diff)-mostChanges]
	again := start("true")
	if err := writeBelow(again, "changes.diff", done.Diff); err != nil {
		t.Fatal(err)
	}
	if err := must(Containers(t.Context(), sandbox.Box{Work: again}, "cd /work/repo && git apply --index /work/changes.diff", func(time.Duration, []byte) {})); err != nil {
		t.Fatal(err)
	}
	want, got := contents(t, filepath.Join(finished, "repo")), contents(t, filepath.Join(again, "repo"))
	delete(want, "out/all.js")
	delete(want, "run.log")
	if len(want) != 7 || !maps.Equal(want, got) {
		for name := range want {
			if got[name] != want[name] {
				t.Errorf("%s was %.80q and is %.80q", name, want[name], got[name])
			}
		}
		t.Errorf("rebuilt %d files, want %d", len(got), len(want))
	}
}

func contents(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	root := os.DirFS(dir)
	err := fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.Name() == ".git" {
			return fs.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		raw, err := fs.ReadFile(root, path)
		out[path] = fmt.Sprintf("%s, runs %t: %s", info.Mode().Type(), info.Mode()&0o100 != 0, raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
