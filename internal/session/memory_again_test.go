package session

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func jobsSum(t *testing.T, folder string) string {
	t.Helper()
	sum := sha256.New()
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			if err == nil && entry.Name() == earlier.Folder {
				return filepath.SkipDir
			}
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(folder, path)
		sum.Write([]byte(filepath.ToSlash(name) + "\x00"))
		sum.Write(raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func asFixed(t *testing.T, name string, parts int) string {
	t.Helper()
	page, err := os.ReadFile("../../sessions/" + name)
	if err != nil {
		t.Fatal(err)
	}
	fixed := regexp.MustCompile("(?m)^\\| \\[`([^`]+)`\\]\\([^)]+\\) \\| `([0-9a-f]{64})` \\|$").FindAllStringSubmatch(string(page), -1)
	if len(fixed) != parts {
		t.Fatalf("%d parts are fixed", len(fixed))
	}
	for _, row := range fixed {
		path, sum := filepath.Join("..", "..", row[1]), ""
		if isDir(path) {
			sum = jobsSum(t, path)
		} else {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			all := sha256.Sum256(raw)
			sum = hex.EncodeToString(all[:])
		}
		if sum != row[2] {
			t.Errorf("%s is not what was fixed: %s", row[1], sum)
		}
	}
	return string(page)
}

func TestTheSecondTestOfAiMemoryIsTheOneThatItsPageFixed(t *testing.T) {
	t.Parallel()
	page := asFixed(t, "memory/again/README.md", 3)
	p := sessionPlan(t, memoryAgainPlan)
	if want := "\n> " + p.SecondNote + "\n"; !strings.Contains(page, want) {
		t.Errorf("the page does not have the sentence %q", p.SecondNote)
	}
	for _, task := range p.Queue {
		if _, err := os.Stat(filepath.Join("..", "..", PassedFolder, task.ID+".md")); err == nil {
			t.Errorf("readers would decide about %s, and the page says that the check does", task.ID)
		}
	}
}

func TestTheSecondTestOfAiMemoryCanAnswerInEveryWay(t *testing.T) {
	for _, c := range []struct {
		alone   int
		side    string
		verdict string
	}{
		{0, "own-memory", result.QualityHeld},
		{6, "own-memory", result.QualityBetter},
		{5, "own-memory", result.QualityHeld},
		{1, "ai-memory", result.QualityHeld},
		{2, "ai-memory", result.QualityNotProven},
		{6, "ai-memory", result.QualityNotProven},
		{7, "ai-memory", result.QualityWorse},
	} {
		p, left := sessionPlan(t, memoryAgainPlan), c.alone
		_, out := publishFrom(t, p, filepath.Base(memoryAgainPlan), p.Sizes["final"], func(_ *Publication, rec *Recording) {
			for i := range rec.Sessions {
				row := &rec.Sessions[i]
				at := slices.IndexFunc(p.Queue, func(task Task) bool { return task.ID == row.Task })
				if row.Arm == c.side && (row.Run-1)*len(p.Queue)+at < c.alone {
					refusedBy(row)
					left--
				}
			}
		})
		right, _ := only(t, out, "ai-memory", "own-memory").Outcomes.Get("right answer")
		t.Logf("%d of 60 pairs where only %s is wrong: %q, %+v", c.alone, c.side, right.Verdict, right.Pairs)
		if left != 0 || right.Verdict != c.verdict || right.Pairs.Pairs != 60 || right.Pairs.Questions != 1 {
			t.Errorf("%d of 60 pairs where only %s is wrong: %q", c.alone, c.side, right.Verdict)
		}
	}
}
