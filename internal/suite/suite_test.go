package suite

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/part"
)

const longestPart = 15 * 60

func module(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files["go.mod"] = "module example.com/demo\n\ngo 1.27\n"
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func workflow(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../.github/workflows/verify.yml")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func partsOnGitHub(t *testing.T) int {
	t.Helper()
	before, _, found := strings.Cut(workflow(t), "aibench test --part")
	if !found {
		t.Fatal("GitHub runs no part of the tests")
	}
	list, _, _ := strings.Cut(before[strings.LastIndex(before, "part: ["):], "]")
	return strings.Count(list, "/")
}

func TestEveryPartIsStartedOnGitHub(t *testing.T) {
	lists := regexp.MustCompile(`(?m)^\s+part: \[(.*)\]$`).FindAllStringSubmatch(workflow(t), -1)
	if len(lists) != 3 {
		t.Fatalf("%d jobs are split into parts", len(lists))
	}
	for _, list := range lists {
		named := strings.Split(list[1], ", ")
		for i, one := range named {
			if one != fmt.Sprintf("%d/%d", i+1, len(named)) {
				t.Errorf("part %d of %d is called %q", i+1, len(named), one)
			}
		}
	}
}

func TestEveryTestIsInExactlyOnePart(t *testing.T) {
	all, err := All(t.Context(), "../..")
	if err != nil {
		t.Fatal(err)
	}
	n := partsOnGitHub(t)
	var got []string
	for i := range n {
		own := Part(part.Part{Number: i + 1, Of: n}, all)
		if s := Seconds(own); s > longestPart {
			t.Errorf("part %d of %d takes %.0f seconds, name more parts in verify.yml", i+1, n, s)
		}
		for _, one := range calls(own, all) {
			for _, t := range one.tests {
				if !strings.Contains(t.Name, "/") {
					got = append(got, t.Package+" "+t.Name)
				}
			}
		}
	}
	list := exec.CommandContext(t.Context(), "go", "test", "-list=.", "./...")
	list.Dir = "../.."
	raw, err := list.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, raw)
	}
	var want, names []string
	for line := range strings.Lines(string(raw)) {
		field := strings.Fields(line)
		if len(field) == 1 {
			names = append(names, field[0])
			continue
		}
		for _, name := range names {
			want = append(want, strings.TrimPrefix(field[1], "github.com/versatile-sh/ai-tool-bench/")+" "+name)
		}
		names = nil
	}
	slices.Sort(want)
	slices.Sort(got)
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("%d tests exist and the parts run %d", len(want), len(got))
	}
}

func TestATestWithoutATimeCountsAsMuchAsTheSlowestQuarter(t *testing.T) {
	root := module(t, map[string]string{"a_test.go": "package demo\n\nimport \"testing\"\n\nfunc TestOld(t *testing.T) {}\n\nfunc TestNew(t *testing.T) {}\n\nfunc Testify() {}\n"})
	all, err := list(t.Context(), root, map[key]float64{{".", "TestOld"}: 0, {"x", "B"}: 1, {"x", "C"}: 2, {"x", "D"}: 3, {"x", "E"}: 40, {"x", "F"}: 60})
	if err != nil || len(all) != 2 || all[0].Seconds != 0 || all[1].Seconds != 50 {
		t.Errorf("got %+v and %v", all, err)
	}
}

func TestPartsAreBalancedByTimeAndSmallPackagesStayWhole(t *testing.T) {
	all := []Test{{"big", "A", 100, ""}, {"big", "B", 90, ""}, {"big", "C", 10, ""}, {"small", "D", 1, ""}, {"small", "E", 2, ""}}
	one, two := Part(part.Part{Number: 1, Of: 2}, all), Part(part.Part{Number: 2, Of: 2}, all)
	if !slices.Equal(one, []Test{all[0], all[3], all[4]}) || !slices.Equal(two, []Test{all[1], all[2]}) {
		t.Errorf("got %v and %v", one, two)
	}
	if c := calls(one, all); len(c) != 2 || c[0].run != nil || !slices.Equal(c[0].packages, []string{"./small"}) || !slices.Equal(c[1].run, []string{"^A$"}) {
		t.Errorf("got %+v", c)
	}
}

func TestEverySubtestOfASplitFunctionRunsOnce(t *testing.T) {
	root := module(t, map[string]string{"a_test.go": "package demo\n\nimport \"testing\"\n\nfunc TestSlow(t *testing.T) {\n\tfor _, name := range []string{\"one (1|2)\", \"two\", \"deep/three\", \"new\"} {\n\t\tt.Run(name, func(t *testing.T) {\n\t\t\tt.Skip(name + \" ran\")\n\t\t})\n\t}\n}\n"})
	all, err := list(t.Context(), root, map[key]float64{
		{".", "TestSlow"}: 100, {".", "TestSlow/one_(1|2)"}: 90, {".", "TestSlow/two"}: 80, {".", "TestSlow/deep/three"}: 70, {".", "TestSlow/gone"}: 60,
	})
	if err != nil || len(all) != 5 {
		t.Fatalf("got %+v and %v", all, err)
	}
	for _, n := range []int{1, 3} {
		var out strings.Builder
		for i := range n {
			if err := run(t.Context(), root, Part(part.Part{Number: i + 1, Of: n}, all), all, &out); err != nil {
				t.Errorf("part %d of %d: %v", i+1, n, err)
			}
		}
		for _, name := range []string{"one (1|2)", "two", "deep/three", "new"} {
			if ran := strings.Count(out.String(), name+" ran"); ran != 1 {
				t.Errorf("in %d parts %q ran %d times", n, name, ran)
			}
		}
		if !strings.Contains(out.String(), "gone . TestSlow/gone") {
			t.Errorf("in %d parts nobody is told about the subtest that is gone", n)
		}
		if t.Failed() {
			t.Log(out.String())
		}
	}
}

func TestAFailureASkipAndALateTestAreSeen(t *testing.T) {
	root := module(t, map[string]string{
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestFails(t *testing.T) {\n\tt.Run(\"inner\", func(t *testing.T) {\n\t\tt.Error(\"the reason\")\n\t})\n}\n\nfunc TestQuiet(t *testing.T) {\n\tt.Log(\"nobody needs this\")\n}\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestLater(t *testing.T) {}\n\nfunc TestSkips(t *testing.T) {\n\tt.Skip(\"no computer\")\n}\n",
		"c/c_test.go": "package c\n\nfunc TestBroken(t *testing.T) {}\n",
		File:          "",
	})
	var out strings.Builder
	if err := Run(t.Context(), root, part.Part{}, &out); err == nil {
		t.Error("a failed test is no error")
	}
	for _, want := range []string{"5 of 5 tests", "the reason", "FAIL a ", "ok   b ", "time b TestLater ", "skip b TestSkips", "no computer", "undefined: testing", "FAIL c "} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is missing", want)
		}
	}
	if strings.Contains(out.String(), "nobody needs this") {
		t.Error("the output of a test that passed is shown")
	}
	if t.Failed() {
		t.Log(out.String())
	}
}

func TestOneFailureIsEnoughForARedPart(t *testing.T) {
	for name, body := range map[string]string{"green": "", "red": "t.Fail()", "without a build": "t.Nothing()"} {
		root := module(t, map[string]string{"a_test.go": "package demo\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\t" + body + "\n}\n", File: ""})
		var out strings.Builder
		if err := Run(t.Context(), root, part.Part{}, &out); (err == nil) != (name == "green") {
			t.Errorf("%s: got %v\n%s", name, err, out.String())
		}
	}
}

func TestTestsThatRunAtOnceShareTheClock(t *testing.T) {
	var out strings.Builder
	entries := map[key]bool{{"p", "TestA"}: true, {"p", "TestB"}: true, {"p", "TestC"}: true, {"p", "TestC/slow"}: true, {"p", "TestD"}: true}
	w := watch{out: &out, short: map[string]string{"p": "p"}, entry: entries, running: map[key]bool{}, spent: map[key]float64{}, said: map[key]string{}}
	start := time.Unix(0, 0)
	for _, e := range []struct {
		at           int
		action, test string
	}{
		{0, "run", "TestA"}, {1, "pause", "TestA"}, {1, "run", "TestB"}, {2, "run", "TestB/inner"}, {4, "pass", "TestB/inner"}, {4, "pass", "TestB"},
		{4, "run", "TestC"}, {4, "pause", "TestC"}, {5, "cont", "TestA"}, {5, "cont", "TestC"}, {9, "run", "TestC/slow/x"}, {13, "pass", "TestC/slow/x"},
		{15, "pass", "TestC"}, {16, "run", "TestA/x"}, {16, "run", "TestA/y"}, {16, "run", "TestD"}, {19, "pass", "TestD"}, {19, "fail", "TestA"},
	} {
		w.see(event{Time: start.Add(time.Duration(e.at) * time.Second), Action: e.action, Package: "p", Test: e.test})
	}
	if out.String() != "time p TestB 3.0\ntime p TestC 3.0\ntime p TestC/slow 2.0\ntime p TestD 1.0\ntime p TestA 9.0\n" {
		t.Error(out.String())
	}
}

func TestTheTimesOfLogsAreKept(t *testing.T) {
	root := module(t, map[string]string{
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {}\n\nfunc TestTwo(t *testing.T) {}\n\nfunc TestNever(t *testing.T) {}\n",
		"first.log":   "test (part 1/2)\t2026-12-24T12:00:00Z time a TestOne 3.5\ntime a TestTwo 1.0\r\n",
		"second.log":  "time a TestTwo 7.0\ntime a TestGone 9.0\ntime a TestTwo\ngone a TestTwo/x: take its line out\n",
		File:          "a TestNever 2.0\na TestTwo 5.0\na TestTwo/x 1.0\na TestTwo/y 1.0\n",
	})
	if err := Learn(t.Context(), root, filepath.Join(root, "first.log"), filepath.Join(root, "second.log")); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(filepath.Join(root, File)); err != nil || string(raw) != "a\tTestOne\t3.5\na\tTestTwo\t7.0\na\tTestTwo/y\t1.0\na\tTestNever\t2.0\n" {
		t.Errorf("%v: %s", err, raw)
	}
}

func TestEveryChangeOfTheReadersHasATimeOfItsOwn(t *testing.T) {
	const compared = "TestTheCheckDecidesAboutAChangeAsTwoReadersDid/"
	all, err := All(t.Context(), "../..")
	if err != nil {
		t.Fatal(err)
	}
	patches, err := filepath.Glob("../../sessions/held-out/*/*/*/*.patch")
	if err != nil || len(patches) == 0 {
		t.Fatalf("no changes were found: %v", err)
	}
	for _, patch := range patches {
		job := filepath.Dir(patch)
		set := filepath.Dir(job)
		name := compared + filepath.Base(filepath.Dir(set)) + "-" + filepath.Base(set) + "/" + filepath.Base(job)
		if !slices.ContainsFunc(all, func(one Test) bool { return one.Name == name || strings.HasPrefix(one.Name, name+"/") }) {
			t.Errorf("%s has no time in %s, so a part can run far too long", name, File)
		}
	}
}
