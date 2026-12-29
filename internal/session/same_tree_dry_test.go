//go:build dry

package session

import (
	"maps"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
)

func gitIn(t *testing.T, repository, files string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = files
	cmd.Env = append(os.Environ(), "GIT_DIR="+repository, "GIT_WORK_TREE="+files, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v in %s: %v", args, files, err)
	}
	return strings.TrimSpace(string(out))
}

// It adds the files of each project to an empty repository, as the recorder does, and writes the list when it is another one.
func TestDryTheTreesAreAsListed(t *testing.T) {
	all, _ := comparedPins(t)
	list := treesHead
	for _, key := range slices.Sorted(maps.Keys(all)) {
		in := all[key]
		name := strings.ToLower(strings.NewReplacer("-", "_", ".", "_").Replace(path.Base(in.URL)))
		files, err := inputs.Fetch(t.Context(), name, in.Pin())
		if err != nil {
			t.Fatal(err)
		}
		fresh := t.TempDir()
		gitIn(t, fresh, files, "init", "-q")
		gitIn(t, fresh, files, "add", "-A", "-f")
		is := otherTree
		if gitIn(t, fresh, files, "write-tree") == gitIn(t, files+"/.git", files, "rev-parse", "HEAD^{tree}") {
			is = sameTree
		}
		list += key + "\t" + is + "\n"
	}
	if old, err := os.ReadFile(treesFile); err == nil && string(old) == list {
		return
	}
	if err := os.WriteFile(treesFile, []byte(list), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Errorf("%s was another one and is written again", treesFile)
}
