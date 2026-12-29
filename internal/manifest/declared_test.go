package manifest

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestEveryCaseThatWaitsForItsRecordingCanBePublished(t *testing.T) {
	found := 0
	err := filepath.WalkDir("../../sessions", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".toml") {
			return err
		}
		var kind struct {
			Metrics []map[string]any
			Arms    []map[string]any
		}
		if _, err := toml.DecodeFile(path, &kind); err != nil {
			return err
		}
		if kind.Metrics == nil || kind.Arms == nil {
			return nil
		}
		var c Case
		if _, err := toml.DecodeFile(path, &c); err != nil {
			return err
		}
		found++
		if err := errors.Join(c.checkArms(), c.checkMain(), c.checkMetrics()); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found < 30 {
		t.Errorf("only %d case files were found", found)
	}
}
