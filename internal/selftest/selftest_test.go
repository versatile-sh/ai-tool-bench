package selftest

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
		"survives":          {"return 1", "return 2", "SURVIVED  x\n0 of 1 breaks caught\n"},
		"text is missing":   {"n / 9", "n", "REFUSED (the text to break appears 0 times)  x\n"},
		"text is ambiguous": {"func", "fun", "REFUSED (the text to break appears 2 times)  x\n"},
		"does not compile":  {"n / 2", "n / ", "REFUSED (the broken program does not build)  x\n    # example.com/demo"},
	} {
		t.Run(name, func(t *testing.T) {
			root := demo(t, half)
			var out strings.Builder
			missed, err := check(t.Context(), root, []Break{{What: "x", File: "half.go", Old: c.old, New: c.new, Packages: []string{"."}}}, 1, &out)
			if !strings.HasPrefix(out.String(), c.want) || err != nil || slices.Equal(missed, []string{"x"}) == (name == "caught") {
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
	if missed, err := check(t.Context(), root, breaks, 1, &out); missed != nil || err != nil {
		t.Errorf("got %v and %s", err, out.String())
	}
}

func reader(t *testing.T, also string) (root string, files []string) {
	t.Helper()
	root, files = demo(t, half), []string{"lib/check.sh", "lib/other.sh", also}
	const reads = "package demo\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestReads(t *testing.T) {\n\tfor _, name := range []string{\"lib/check.sh\", \"ALSO\"} {\n\t\tif raw, err := os.ReadFile(name); string(raw) != \"right\" {\n\t\t\tt.Fatal(name, string(raw), err)\n\t\t}\n\t}\n}\n"
	if err := os.WriteFile(filepath.Join(root, "reads_test.go"), []byte(strings.Replace(reads, "ALSO", also, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if err := errors.Join(os.MkdirAll(filepath.Join(root, filepath.Dir(name)), 0o755), os.WriteFile(filepath.Join(root, name), []byte("right"), 0o755)); err != nil {
			t.Fatal(err)
		}
	}
	return root, files
}

func wrongIn(file string) Break {
	return Break{What: file, File: file, Old: "right", New: "wrong", Packages: []string{"."}, Run: "Reads"}
}

func TestAMistakeThatTheCompilerDoesNotReadIsPlantedInACopy(t *testing.T) {
	root, files := reader(t, ".cache/download")
	var out strings.Builder
	if _, err := check(t.Context(), root, []Break{wrongIn("lib/check.sh"), wrongIn("lib/other.sh")}, 2, &out); err != nil || out.String() != "caught  lib/check.sh\nSURVIVED  lib/other.sh\n1 of 2 breaks caught\n" {
		t.Errorf("got %v and %s", err, out.String())
	}
	for _, name := range files {
		if raw, err := os.ReadFile(filepath.Join(root, name)); string(raw) != "right" {
			t.Errorf("%s was changed: %v", name, err)
		}
	}
	if left, err := filepath.Glob(filepath.Join(root, cache, "*")); len(left) != 1 || err != nil {
		t.Errorf("the copies are still there: %v %v", left, err)
	}
}

func TestATestThatFailsInACleanCopyProvesNothing(t *testing.T) {
	root, _ := reader(t, ".git")
	var out strings.Builder
	if _, err := check(t.Context(), root, []Break{wrongIn("lib/check.sh")}, 1, &out); err == nil || !strings.Contains(err.Error(), "already fail") {
		t.Errorf("got %v and %s", err, out.String())
	}
}

func readByTheCompiler(t *testing.T, folder string) map[string][]string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "list", "-deps", "-test", "-json=Dir,ImportPath,Deps,GoFiles", "./...")
	cmd.Dir = folder
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	type listed struct {
		Dir, ImportPath string
		Deps, GoFiles   []string
	}
	files, tests := map[string][]string{}, []listed{}
	for in := json.NewDecoder(strings.NewReader(string(raw))); ; {
		var one listed
		if err := in.Decode(&one); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		for _, name := range one.GoFiles {
			files[one.ImportPath] = append(files[one.ImportPath], filepath.Join(one.Dir, name))
		}
		if strings.HasSuffix(one.ImportPath, ".test") {
			tests = append(tests, one)
		}
	}
	reads := map[string][]string{}
	for _, one := range tests {
		for _, dependency := range one.Deps {
			reads[one.Dir] = append(reads[one.Dir], files[dependency]...)
		}
	}
	return reads
}

func TestEveryPublishedBreakReachesItsTests(t *testing.T) {
	breaks, err := load(files)
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	reads := map[string]map[string][]string{}
	for _, b := range breaks {
		if !b.compiled() {
			if slices.ContainsFunc(strings.Split(b.File, "/"), func(name string) bool { return slices.Contains(notCopied, name) }) {
				t.Errorf("%s: a copy of the project does not have %s", b.What, b.File)
			}
			continue
		}
		folder := filepath.Join(root, module(root, b.File))
		if reads[folder] == nil {
			reads[folder] = readByTheCompiler(t, folder)
		}
		if !slices.ContainsFunc(b.Packages, func(name string) bool {
			return slices.Contains(reads[folder][filepath.Join(folder, name)], filepath.Join(root, b.File))
		}) {
			t.Errorf("%s: the compiler does not read %s for the tests of %v, so they cannot see the mistake", b.What, b.File, b.Packages)
		}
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
