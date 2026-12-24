package selftest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func module(t *testing.T, code string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":       "module example.com/demo\n\ngo 1.27\n",
		"half.go":      code,
		"half_test.go": "package demo\n\nimport \"testing\"\n\nfunc TestHalf(t *testing.T) {\n\tif Half(4) != 2 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const half = "package demo\n\n// Unused is not tested.\nfunc Unused() int { return 1 }\n\nfunc Half(n int) int { return n / 2 }\n"

func TestABreakIsCaughtSurvivesOrIsRefused(t *testing.T) {
	for name, c := range map[string]struct{ old, new, want string }{
		"caught":            {"n / 2", "n / 3", "caught  x\n1 of 1 breaks caught"},
		"survives":          {"return 1", "return 2", "SURVIVED  x\n0 of 1 breaks caught"},
		"text is missing":   {"n / 9", "n", "REFUSED (the text to break appears 0 times)"},
		"text is ambiguous": {"func", "fun", "REFUSED (the text to break appears 2 times)"},
		"does not compile":  {"n / 2", "n / ", "REFUSED (the broken program does not build"},
	} {
		t.Run(name, func(t *testing.T) {
			root := module(t, half)
			var out strings.Builder
			caught, err := check(t.Context(), root, []Break{{What: "x", File: "half.go", Old: c.old, New: c.new, Packages: []string{"."}}}, 1, &out)
			if !strings.Contains(out.String(), c.want) || err != nil || (caught == 1) != (name == "caught") {
				t.Errorf("got %v and %s", err, out.String())
			}
			if raw, _ := os.ReadFile(filepath.Join(root, "half.go")); string(raw) != half {
				t.Error("the original file was changed")
			}
		})
	}
}

func TestNothingIsLearnedFromTestsThatAlreadyFail(t *testing.T) {
	root := module(t, strings.Replace(half, "n / 2", "n / 3", 1))
	_, err := check(t.Context(), root, []Break{{What: "x", File: "half.go", Old: "n / 3", New: "n", Packages: []string{"."}}}, 1, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "already fail") {
		t.Errorf("got %v", err)
	}
}

func TestEveryPublishedBreakStillApplies(t *testing.T) {
	breaks, err := load(files)
	if err != nil || len(breaks) == 0 {
		t.Fatal(err)
	}
	for _, b := range breaks {
		raw, err := os.ReadFile(filepath.Join("../..", b.File))
		if err != nil {
			t.Error(err)
			continue
		}
		if n := strings.Count(string(raw), b.Old); n != 1 {
			t.Errorf("%s: the text appears %d times in %s", b.What, n, b.File)
		}
	}
}

func TestOnlyAFailedTestCatchesABreak(t *testing.T) {
	for name, c := range map[string]struct {
		output string
		passed bool
		want   string
	}{
		"a test failed":     {"--- FAIL: TestX\nFAIL\n", false, ""},
		"every test passed": {"ok\n", true, "SURVIVED"},
		"no build":          {"FAIL x [build failed]\n", false, "does not build"},
		"out of time":       {"panic: test timed out after 45m0s\nFAIL x 2700s\n", false, "out of time"},
	} {
		err := judge(c.output, c.passed)
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
