//go:build go1.24

package facts

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/perplexityai/bumblebee/hiddencheck/hidden"
	"github.com/perplexityai/bumblebee/internal/ecosystem/yarn"
	"github.com/perplexityai/bumblebee/internal/model"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

func TestNameInTheList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "yarn.lock")
	lock := "old-lodash@npm:lodash@3.10.1:\n  version \"3.10.1\"\n"
	if err := os.WriteFile(path, []byte(lock), 0o600); err != nil {
		t.Fatal(err)
	}
	var names []string
	scanner := yarn.Scanner{MaxFileSize: 1 << 20, Emit: func(r model.Record) { names = append(names, r.NormalizedName) }}
	if err := scanner.ScanLockfile(path, model.Record{}); err != nil || len(names) != 1 || names[0] != "old-lodash" {
		t.Fatalf("the question has another answer now: %q, %v", names, err)
	}
	says(t, "that the record has the name old-lodash", `old-lodash[^\n]{0,160}\b(name|alias|record|report|list|appear|show|3\.10\.1)|\b(name|alias|record|report|list|appear|show)\w*[^\n]{0,160}old-lodash|\balias\b`)
}

func TestSearchForTheRealName(t *testing.T) {
	says(t, "that a search for lodash does not find it", `\b(no|not|n't|miss\w*|never|cannot|without|only (for|under)|wrong)\b`)
}
