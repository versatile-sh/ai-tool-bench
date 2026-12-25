package session

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/engine"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	longChange = 64 << 10
	leftOut    = "Left out: "
)

var (
	fileOfChange = regexp.MustCompile(`(?m)^diff --git `)
	newInFolder  = regexp.MustCompile(`\Adiff --git "?a/([^/\s]+)/[^\n]*\nnew file mode `)
)

func publishWork(from, to string, rows []Row) error {
	for i := range rows {
		if err := rows[i].publishWork(from, to); err != nil {
			return err
		}
	}
	return nil
}

func (row *Row) publishWork(from, to string) error {
	if engine.NamesPerson(row.Unclear) {
		return fmt.Errorf("%s: what its readers saw has the address of a person, so it cannot be published", row.folder())
	}
	if row.Diff != "" {
		changes, err := os.ReadFile(filepath.Join(from, row.Diff))
		if err != nil {
			return err
		}
		if row.Unchanged = len(changes) == 0; row.Unchanged {
			row.Diff = ""
		}
	}
	return errors.Join(row.publishFile(from, to, &row.Diff), row.publishFile(from, to, &row.CheckOutput), publishWork(from, to, row.Second))
}

func (row *Row) publishFile(from, to string, name *string) error {
	if *name == "" {
		return nil
	}
	saved, err := os.ReadFile(filepath.Join(from, *name))
	text := shortened(string(saved))
	switch {
	case err != nil:
		return err
	case onlyVerdicts(text):
		*name = ""
		return nil
	case engine.NamesPerson(text):
		*name, row.WorkWithheld = "", result.NamesPerson
		return nil
	}
	path := filepath.Join(to, *name)
	return errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o600))
}

func shortened(change string) string {
	if len(change) <= longChange {
		return change
	}
	starts := fileOfChange.FindAllStringIndex(change, -1)
	files, folders, added := make([]string, len(starts)), make([]string, len(starts)), map[string][]string{}
	for i := range starts {
		end := len(change)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		files[i] = change[starts[i][0]:end]
		if m := newInFolder.FindStringSubmatch(files[i]); m != nil {
			folders[i], added[m[1]] = m[1], append(added[m[1]], files[i])
		}
	}
	var out strings.Builder
	left := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(added)) {
		if text := strings.Join(added[name], ""); len(text) > longChange {
			left[name] = true
			fmt.Fprintf(&out, leftOut+"%d new files in %s/, %d bytes of this change, SHA-256 %x\n", len(added[name]), name, len(text), sha256.Sum256([]byte(text)))
		}
	}
	if len(left) == 0 {
		return change
	}
	for i, file := range files {
		if !left[folders[i]] {
			out.WriteString(file)
		}
	}
	return out.String()
}

func onlyVerdicts(text string) bool {
	for line := range strings.Lines(text) {
		if word, _, _ := strings.Cut(strings.TrimSpace(line), " "); !slices.Contains([]string{"", passes, fails, isUnclear}, word) {
			return false
		}
	}
	return true
}
