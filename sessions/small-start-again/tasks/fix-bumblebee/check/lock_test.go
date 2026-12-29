//go:build go1.24

package lock

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/perplexityai/bumblebee/internal/ecosystem/yarn"
	"github.com/perplexityai/bumblebee/internal/model"
)

func listed(t *testing.T, lock string) []string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "yarn.lock")
	if err := os.WriteFile(path, []byte(lock), 0o600); err != nil {
		t.Fatal(err)
	}
	var all []string
	scanner := yarn.Scanner{MaxFileSize: 1 << 20, Emit: func(r model.Record) { all = append(all, r.PackageName+" "+r.Version) }}
	if err := scanner.ScanLockfile(path, model.Record{}); err != nil {
		t.Fatal(err)
	}
	return all
}

func want(t *testing.T, lock string, right ...string) {
	t.Helper()
	if got := listed(t, lock); !slices.Equal(got, right) {
		t.Errorf("the scan gives %q, not %q", got, right)
	}
}

func TestVersionOfTheEntry(t *testing.T) {
	want(t, "# yarn lockfile v1\n\nboard2d@^1.0.0:\n  version \"1.0.0\"\n  resolved \"x\"\n  dependencies:\n    version \"^0.1.0\"\n", "board2d 1.0.0")
	want(t, "a@^1.0.0:\n  version \"1.2.3\"\n  dependencies:\n    b \"^2.0.0\"\n    version \"^0.1.0\"\n  optionalDependencies:\n    version \"^0.2.0\"\n", "a 1.2.3")
}

func TestFormatOfNewerVersions(t *testing.T) {
	want(t, "__metadata:\n  version: 6\n  cacheKey: 8\n\n\"board2d@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"board2d@npm:1.0.0\"\n  dependencies:\n    version: \"npm:^0.1.0\"\n  languageName: node\n", "board2d 1.0.0")
	want(t, "\"p@npm:^3.0.0\":\n  version: 3.1.0\n  peerDependencies:\n    version: \"*\"\n  linkType: hard\n", "p 3.1.0")
}

func TestOtherEntriesStay(t *testing.T) {
	want(t, "a@^1.0.0:\n  version \"1.0.0\"\n  dependencies:\n    version \"^0.1.0\"\n\nb@^2.0.0:\n  version \"2.2.0\"\n\nversion@^0.1.0:\n  version \"0.1.2\"\n\n\"@s/c@^3.0.0\":\n  version \"3.0.0\"\n  dependencies:\n    versions \"^1.0.0\"\n",
		"a 1.0.0", "b 2.2.0", "version 0.1.2", "@s/c 3.0.0")
}
