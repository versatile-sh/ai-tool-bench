package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
)

const (
	facts = `[[faults]]
name = "old value"
[[faults]]
name = "lost error"
[[traps]]
name = "one lock"
`
	oneKnown = `[[line]]
job = "a"
says = "old value"
text = "a.go:3: Get gives what Delete has removed"
why = "planted"
`
	reports = `COUNT found 1 2
REPORT a planted: old value | a.go:1: old
REPORT a right: something known | a.go:2: slow
OPEN a a.go:4: the error of Close is lost
READ a planted: lost error | a.go:5: Close
OPEN a a.go:6: a race | two calls
PASS old value
`
)

func save(t *testing.T, dir string, files map[string]string) string {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), private); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func small(t *testing.T) (bench, *bytes.Buffer) {
	t.Helper()
	said := &bytes.Buffer{}
	return bench{say: said, test: save(t, t.TempDir(), map[string]string{
		"READING.md":                             "how to read",
		"reading/known.toml":                     oneKnown,
		"tasks/a/check/facts.toml":               facts,
		"tasks/a/answers/wrong-traps/review.txt": "They must be repaired:\n\n- a.go:7: the lock is useless\n",
		"tasks/a/answers/wrong-style/review.txt": "a.go:9: the name is short\n",
	})}, said
}

func recording(t *testing.T, part string, outputs ...string) string {
	t.Helper()
	files, rows := map[string]string{}, []map[string]string{{"arm": "a side that never ended"}}
	for i, said := range outputs {
		name := fmt.Sprintf("proof/%d/check.txt", i)
		files[name], rows = said, append(rows, map[string]string{"arm": "some side", "check_output": name})
	}
	raw, err := json.Marshal(map[string]any{"part": part, "sessions": rows})
	if err != nil {
		t.Fatal(err)
	}
	files["sessions.json"] = string(raw)
	return save(t, t.TempDir(), files)
}

func gathered(t *testing.T, b bench, folder string, all bool) []line {
	t.Helper()
	_, lines, err := b.gather(folder, all)
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

func reader(t *testing.T, lines []line, says map[string]string) string {
	t.Helper()
	var out strings.Builder
	for _, one := range lines {
		answer := one.Says
		for part, other := range says {
			if strings.Contains(one.Text, part) {
				answer = other
			}
		}
		fmt.Fprintf(&out, "%s\t%s\tbecause of %s\n", one.Key, answer, answer)
	}
	return save(t, t.TempDir(), map[string]string{"a/read.tsv": out.String()})
}

func two(folder ...string) (*joined, map[string]string) {
	folders := map[string]string{}
	for i, dir := range folder {
		folders[order[i]] = dir
	}
	return &joined{Part: "p", Date: "2026-12-24", Readers: map[string]string{first: "m", second: "n", third: "m"}}, folders
}

func TestEveryLineIsReadOnceAndNobodySeesTheSide(t *testing.T) {
	b, _ := small(t)
	many := ""
	for i := range drawn + 50 {
		many += fmt.Sprintf("REPORT a planted: old value | a.go:1: old %d\n", i)
	}
	folder := recording(t, "p", reports, reports, many)
	for _, c := range []struct {
		all           bool
		placed, lines int
	}{{false, drawn, drawn + 6}, {true, drawn + 52, drawn + 58}} {
		lines, kinds := gathered(t, b, folder, c.all), map[string]int{}
		for _, one := range lines {
			kinds[one.Kind]++
			if one.Kind == open && one.Says != "" {
				t.Errorf("the program has decided about %q already", one.Text)
			}
		}
		if len(lines) != c.lines || kinds[open] != 3 || kinds[placed] != c.placed || kinds[known] != 3 {
			t.Errorf("all %t: %d lines, %v", c.all, len(lines), kinds)
		}
		if raw, err := json.Marshal(lines); err != nil || strings.Contains(string(raw), "side") {
			t.Errorf("the lines name a side: %v", err)
		}
	}
	if _, _, err := b.gather(recording(t, "", reports), false); err == nil {
		t.Error("nobody knows where the readings of a recording without a part belong")
	}
}

func TestALineOfAReaderIsTakenLiterally(t *testing.T) {
	planted := []string{"old value", "lost error"}
	for text, want := range map[string]string{
		"k\tright\twhy":                      right,
		"k\t`old value`\twhy":                "old value",
		"k\tlost error + old value\twhy":     "old value + lost error",
		"k\tstyle\tit is a matter of taste.": style,
		"k\tright\t":                         "",
		"k\tright":                           "",
		"k\tOld value\twhy":                  "",
		"k\told value + right\twhy":          "",
		"k\told value\twhy\tand something":   "",
	} {
		_, got, err := answer(text, planted)
		if (err == nil) != (want != "") || err == nil && got.Says != want {
			t.Errorf("%q is read as %q, %v", text, got.Says, err)
		}
	}
}

func TestTwoReadersDecideAndAThirdOneWhereTheyDiffer(t *testing.T) {
	b, said := small(t)
	lines := gathered(t, b, recording(t, "p", reports), false)
	one := reader(t, lines, map[string]string{"Close": "lost error", "race": wrong})
	other := reader(t, lines, map[string]string{"Close": "lost error", "race": right})
	j, folders := two(one, other)
	apart, both, err := b.join(j, folders, lines)
	if err != nil || len(apart) != 1 || apart[0].Text != "a.go:6: a race | two calls" {
		t.Fatalf("the third reader gets %v, %v", apart, err)
	}
	if text := both(apart[0]); !strings.Contains(text, "because of right") || !strings.Contains(text, "because of wrong") || strings.Contains(text, first) || strings.Contains(text, second) {
		t.Errorf("the third reader sees %q", text)
	}
	j, folders = two(one, other, reader(t, apart, map[string]string{"race": wrong}))
	if apart, _, err = b.join(j, folders, lines); err != nil || len(apart) > 0 {
		t.Fatalf("%v, %v\n%s", apart, err, said)
	}
	if n := j.Counts; n.Open != 3 || n.Third != 1 || n.Placed != 2 || n.PlacedApart != 0 || n.Known != 3 || !maps.Equal(n.KnownApart, map[string]int{first: 0, second: 0}) {
		t.Errorf("%+v", n)
	}
	if err := b.write(j); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(b.test, "tasks", "a", "check", "read.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{
		"text = \"a.go:4: the error of Close is lost\"\nfault = \"lost error\"\nwhy = \"because of lost error\"\n",
		"text = \"a.go:6: a race | two calls\"\nis = \"wrong\"\nwhy = \"because of wrong\"\n",
	} {
		if !strings.Contains(string(raw), part) {
			t.Errorf("read.toml has no %q:\n%s", part, raw)
		}
	}
	if strings.Count(string(raw), "[[report]]") != 3 {
		t.Errorf("read.toml has other lines than the open ones:\n%s", raw)
	}
}

func TestTheReadingsOfOneModelDoNotChangeThoseOfTheOther(t *testing.T) {
	b, _ := small(t)
	says := map[string]string{"Close": "lost error", "race": wrong, "new": right}
	for _, c := range []struct{ part, output string }{{"p", reports}, {"q", reports + "OPEN a a.go:8: something new\n"}, {"p", reports}} {
		lines := gathered(t, b, recording(t, c.part, c.output), false)
		if c.part == "q" && slices.ContainsFunc(lines, func(one line) bool { return strings.Contains(one.Text, "race") }) {
			t.Error("a line that is decided already is read again")
		}
		read := reader(t, lines, says)
		j, folders := two(read, read)
		j.Part = c.part
		if _, _, err := b.join(j, folders, lines); err != nil {
			t.Fatal(err)
		}
		if err := b.write(j); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(b.test, "tasks", "a", "check", "read.toml"))
	if err != nil || strings.Count(string(raw), "[[report]]") != 4 || strings.Count(string(raw), "a race") != 1 || !strings.Contains(string(raw), "something new") {
		t.Errorf("%v\n%s", err, raw)
	}
}

func TestAReaderWhoMissesWhatWeKnowIsReplaced(t *testing.T) {
	b, said := small(t)
	lines := gathered(t, b, recording(t, "p", reports), false)
	good := map[string]string{"Close": "lost error", "race": wrong}
	bad := map[string]string{"Close": "lost error", "race": wrong, "the lock is useless": right}
	j, folders := two(reader(t, lines, good), reader(t, lines, bad))
	_, _, err := b.join(j, folders, lines)
	if err == nil || !strings.Contains(err.Error(), "the second reader") || strings.Contains(err.Error(), "the first reader") {
		t.Error(err)
	}
	if !strings.Contains(said.String(), "the lock is useless: right, and we know that it is wrong") {
		t.Errorf("nobody learns which line it was:\n%s", said)
	}
}

func TestAProgramThatIsWrongTooOftenIsReadOver(t *testing.T) {
	b, _ := small(t)
	folder := recording(t, "p", reports)
	says := map[string]string{"Close": "lost error", "race": wrong, "slow": wrong}
	for _, all := range []bool{false, true} {
		lines := gathered(t, b, folder, all)
		read := reader(t, lines, says)
		j, folders := two(read, read)
		j.All = all
		_, _, err := b.join(j, folders, lines)
		if all != (err == nil) || err != nil && !strings.Contains(err.Error(), "-all") {
			t.Errorf("all %t, and one of two placed lines is wrong: %v", all, err)
		}
		if !all {
			continue
		}
		entries := map[string][]entry{}
		j.entries(entries)
		if !slices.ContainsFunc(entries["a"], func(e entry) bool { return e.Text == "a.go:2: slow" && e.Is == wrong }) || len(entries["a"]) != 4 {
			t.Errorf("%+v", entries)
		}
	}
}

func TestAReaderJudgesEveryLine(t *testing.T) {
	b, _ := small(t)
	lines := gathered(t, b, recording(t, "p", reports), false)
	whole := reader(t, lines, map[string]string{"Close": "lost error", "race": wrong})
	raw, err := os.ReadFile(filepath.Join(whole, "a", "read.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	line, rest, _ := strings.Cut(string(raw), "\n")
	for name, text := range map[string]string{"a line is missing": rest, "a line is there twice": string(raw) + line + "\n", "a key is unknown": string(raw) + "00000000\tright\twhy\n"} {
		dir := save(t, t.TempDir(), map[string]string{"a/read.tsv": text})
		if _, err := b.said(first, dir, lines); err == nil {
			t.Error(name)
		}
	}
	if _, err := b.said(first, whole, lines); err != nil {
		t.Error(err)
	}
}

func TestWeKnowTheAnswersOfManyLines(t *testing.T) {
	for folder, want := range map[string]struct {
		lines, jobs int
		says        map[string]int
	}{
		"..":               {132, 12, map[string]int{"planted": 27, right: 9, wrong: 48, style: 48}},
		"../../../defects": {168, 24, map[string]int{"planted": 24, wrong: 48, style: 96}},
	} {
		b := bench{test: folder}
		lines, err := b.known()
		if err != nil {
			t.Fatal(err)
		}
		jobs, says := map[string]int{}, map[string]int{}
		for _, one := range lines {
			planted, err := b.planted(one.Job)
			if err != nil {
				t.Fatal(err)
			}
			if jobs[one.Job]++; slices.Contains(planted, one.Says) {
				says["planted"]++
			} else {
				says[one.Says]++
			}
			if !report.MatchString(one.Text) {
				t.Errorf("%q does not look like a line of a review", one.Text)
			}
		}
		if len(lines) != want.lines || len(jobs) != want.jobs || !maps.Equal(says, want.says) {
			t.Errorf("%s: %d lines for %d jobs: %v", folder, len(lines), len(jobs), says)
		}
		page, err := os.ReadFile(filepath.Join(folder, "README.md"))
		if err != nil || !strings.Contains(string(page), fmt.Sprintf("Among the lines are %d whose answer we know", want.lines)) {
			t.Errorf("%s has another number, %v", folder, err)
		}
	}
}

func TestAComputerWithoutDockerIsNoChangeThatDoesNotFit(t *testing.T) {
	job := save(t, t.TempDir(), map[string]string{"start.patch": "", "check/facts.toml": facts})
	t.Setenv("PATH", t.TempDir())
	err := fill(t.Context(), filepath.Join(t.TempDir(), "a"), t.TempDir(), job, nil, nil)
	if err == nil || strings.Contains(err.Error(), "does not fit") || !strings.Contains(err.Error(), "docker") {
		t.Errorf("a reader is told %v", err)
	}
}

func TestAPlanWithoutPartsHasItsOwnFolder(t *testing.T) {
	small, _ := small(t)
	plans := t.TempDir()
	if err := os.Rename(small.test, filepath.Join(plans, "reviews")); err != nil {
		t.Fatal(err)
	}
	b := bench{plan: planFile, say: io.Discard, fetch: inputs.Fetch}
	var out []string
	for _, name := range []string{first, second} {
		lines := []line{named("a", "a.go:3: Get gives what Delete has removed", known, "old value"), named("a", "- a.go:7: the lock is useless", known, wrong), named("a", "a.go:9: the name is short", known, style)}
		out = append(out, "-"+name, "m="+reader(t, lines, nil))
	}
	args := append([]string{"join", "-plan", filepath.Join(plans, "reviews.toml"), "-out", filepath.Join(plans, "third"), "-date", "2026-12-29"}, append(out, recording(t, "", "COUNT found 0 2\n"))...)
	if err := b.run(t.Context(), args); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(plans, "reviews", "readings", "reviews.json")); err != nil {
		t.Error(err)
	}
}

func TestAReaderCanTryWhatALineSays(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the libraries and containers")
	}
	var said bytes.Buffer
	b := bench{plan: "../plan.toml", test: "..", say: &said, fetch: inputs.Fetch}
	out := filepath.Join(t.TempDir(), "reader")
	lines := []line{named("picocolors-markup", "markup.js:68: a", open, ""), named("uuid-short", "short.go:63: b", open, "")}
	if err := b.hand(t.Context(), out, lines, func(line) string { return "" }); err != nil {
		t.Fatal(err)
	}
	if err := b.hand(t.Context(), out, lines, func(line) string { return "" }); err == nil {
		t.Error("the folder of another reader is written over")
	}
	for _, c := range []struct {
		job, file, want string
		command         []string
	}{
		{"picocolors-markup", "markup.js", "5\n", []string{"node", "-p", "require('./markup.js').strip('ready').length"}},
		{"uuid-short", "short.go", "ok  \tgithub.com/google/uuid", []string{"go", "test", "-run", "Short", "."}},
	} {
		dir := filepath.Join(out, c.job)
		for _, name := range []string{"after/" + c.file, "facts.toml", "start.patch", "lines.txt"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				t.Error(err)
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "before", c.file)); err == nil {
			t.Errorf("%s was there before the change", c.file)
		}
		text, err := exec.CommandContext(t.Context(), "sh", append([]string{filepath.Join(dir, "try.sh")}, c.command...)...).CombinedOutput()
		if err != nil || !strings.HasPrefix(string(text), c.want) {
			t.Errorf("%v: %v\n%s", c.command, err, text)
		}
	}
}
