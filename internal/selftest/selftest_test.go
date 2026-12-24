package selftest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func demo(t *testing.T, code string) string {
	t.Helper()
	root := t.TempDir()
	fill(t, root, code)
	return root
}

func fill(t *testing.T, root, code string) {
	t.Helper()
	for name, text := range map[string]string{
		"go.mod":       "module example.com/demo\n\ngo 1.27\n",
		"half.go":      code,
		"half_test.go": "package demo\n\nimport \"testing\"\n\nfunc TestHalf(t *testing.T) {\n\tif Half(4) != 2 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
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
			root := demo(t, half)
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
	root := demo(t, strings.Replace(half, "n / 2", "n / 3", 1))
	_, err := check(t.Context(), root, []Break{{What: "x", File: "half.go", Old: "n / 3", New: "n", Packages: []string{"."}}}, 1, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "already fail") {
		t.Errorf("got %v", err)
	}
}

func TestOnlyTheTestsThatABreakNamesHaveToPassBefore(t *testing.T) {
	const fails = "package demo\n\nimport \"testing\"\n\nfunc TestOther(t *testing.T) {\n\tt.Fatal(\"always\")\n}\n"
	asks := func(run string) Break {
		return Break{What: "asks " + run, File: "half.go", Old: "n / 2", New: "n / 3", Packages: []string{"."}, Run: run}
	}
	for name, c := range map[string]struct {
		breaks []Break
		want   string
	}{
		"nobody asks the test that fails": {[]Break{asks("TestHalf"), asks("Half")}, "caught  asks TestHalf\ncaught  asks Half\n2 of 2 breaks caught\n"},
		"one break asks it":               {[]Break{asks("TestHalf"), asks("Other")}, ""},
		"one break asks every test":       {[]Break{asks("TestHalf"), asks("")}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			root := demo(t, half)
			if err := os.WriteFile(filepath.Join(root, "other_test.go"), []byte(fails), 0o644); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			_, err := check(t.Context(), root, c.breaks, 2, &out)
			if out.String() != c.want || (err != nil && strings.Contains(err.Error(), "already fail")) != (c.want == "") {
				t.Errorf("got %v and %s", err, out.String())
			}
		})
	}
}

func TestAProgramWithItsOwnModuleIsBrokenThere(t *testing.T) {
	root := demo(t, half)
	below := filepath.Join(root, "second", "deep")
	if err := os.MkdirAll(below, 0o755); err != nil {
		t.Fatal(err)
	}
	fill(t, below, half)
	if err := os.Rename(filepath.Join(below, "go.mod"), filepath.Join(root, "second", "go.mod")); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	breaks := []Break{
		{What: "x", File: "half.go", Old: "n / 2", New: "n / 3", Packages: []string{"."}},
		{What: "y", File: "second/deep/half.go", Old: "n / 2", New: "n / 4", Packages: []string{"./deep"}},
	}
	if caught, err := check(t.Context(), root, breaks, 1, &out); caught != 2 || err != nil {
		t.Errorf("got %v and %s", err, out.String())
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
