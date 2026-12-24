package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const sayFound = `package main

import "fmt"

func main() { fmt.Println("COUNT found 2 3\nCOUNT alarms 0 0\nPASS job") }
`

func judgedPlan(t *testing.T) string {
	t.Helper()
	dir := written(t, strings.Replace(smallPlan, `check = "check"`, "check = \"/inputs/judge/judge\"\njudge = \"judge\"", 1), smallTask)
	for name, text := range map[string]string{"judge/go.mod": "module judge\n\ngo 1.27\n", "judge/main.go": sayFound} {
		path := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o750), os.WriteFile(path, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestAPlanBringsItsOwnJudge(t *testing.T) {
	inputs.UseCache(t.TempDir())
	t.Cleanup(func() { inputs.UseCache("") })
	dir := judgedPlan(t)
	see := func() (prints, string, string) {
		t.Helper()
		p, err := load(t, dir)
		if err != nil {
			t.Fatal(err)
		}
		now, err := p.prints()
		if err != nil {
			t.Fatal(err)
		}
		folder, err := p.compiled(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(filepath.Join(folder, "judge"))
		if err != nil || info.Mode().Perm()&0o111 == 0 {
			t.Fatalf("no program: %v, %v", info, err)
		}
		return now, folder, settingsOf(t, dir)
	}
	before, folder, settings := see()
	if _, again, _ := see(); again != folder {
		t.Error("the same judge was built twice")
	}
	for file, text := range map[string]string{"judge/main.go": strings.Replace(sayFound, "2 3", "3 3", 1), "tasks/one/check/facts.toml": "[[faults]]\n"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		after, other, changed := see()
		if after.work["one"] != before.work["one"] {
			t.Errorf("%s: a session depends on what judges it", file)
		}
		if after.checks["one"] == before.checks["one"] || changed == settings || (other == folder) != strings.HasPrefix(file, "tasks/") {
			t.Errorf("%s: the change of a judge is not seen", file)
		}
		before, folder, settings = after, other, changed
	}
}

func TestTheJudgeOfAPlanRunsInTheContainerOfTheCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("needs containers")
	}
	if err := sandbox.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	p, err := load(t, judgedPlan(t))
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	if err := p.Workspace(t.Context(), Containers, nil, "", work); err != nil {
		t.Fatal(err)
	}
	done, err := p.Check(t.Context(), Containers, map[string]string{}, p.Queue[0], work)
	if err != nil {
		t.Fatal(err)
	}
	if !done.Correct() || len(done.Counts) != 2 || done.Counts[0] != (Count{"found", 2, 3}) {
		t.Errorf("%+v\n%s", done.Counts, done.Output)
	}
}

func TestTheCountsOfAJudgeAreFieldsOfARow(t *testing.T) {
	type plain Measures
	bare := Measures{Task: "a < b", Arm: "none"}
	want, err := result.JSON([]plain{plain(bare), plain(bare)})
	if err != nil {
		t.Fatal(err)
	}
	if got := asJSON(t, []Measures{bare, bare}); got != string(want) {
		t.Errorf("a row without counts changed:\n%s", got)
	}
	bare.count([]Count{{"found", 1, 4}, {"alarms", 0, 0}})
	var rows []map[string]any
	if err := json.Unmarshal([]byte(asJSON(t, []Measures{bare})), &rows); err != nil {
		t.Fatal(err)
	}
	alarms, there := rows[0]["alarms_pct"]
	if rows[0]["found_pct"] != 25.0 || rows[0]["found_count"] != 1.0 || rows[0]["alarms_count"] != 0.0 || alarms != nil || !there || rows[0]["task"] != "a < b" {
		t.Errorf("%v", rows[0])
	}
	compared := []Measures{bare}
	if err := onlyCompared(compared, "[[metrics]]\nname = \"found\"\nfield = \"found_pct\"\n"); err != nil {
		t.Fatal(err)
	}
	if got := asJSON(t, compared); !strings.Contains(got, `"found_pct"`) || strings.Contains(got, `"alarms_pct"`) || strings.Contains(got, "_count") {
		t.Errorf("a case that compares one count has %s", got)
	}
}

func TestTheRewriteCasesCompareCountsThatTheirCheckPrints(t *testing.T) {
	judge, err := os.ReadFile("../../sessions/rewrite/lib/judge/main.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"comby", "codemod"} {
		var declared struct {
			Metrics []struct {
				Field    string
				Question *bool
			}
		}
		if _, err := toml.DecodeFile("../../sessions/rewrite-"+tool+"-case.toml", &declared); err != nil {
			t.Fatal(err)
		}
		shown := map[string]bool{}
		for _, m := range declared.Metrics {
			name := strings.TrimSuffix(strings.TrimSuffix(m.Field, "_count"), "_pct")
			if name == m.Field || strings.HasPrefix(name, "cache_hit") {
				continue
			}
			if shown[name] = true; !strings.Contains(string(judge), "COUNT "+name+" %d") {
				t.Errorf("%s: the check prints no count with the name %s", tool, name)
			}
			if m.Question == nil || *m.Question {
				t.Errorf("%s: %s is a question, and the case was planned without it", tool, name)
			}
		}
		if !shown["missed"] || !shown["elsewhere"] {
			t.Errorf("%s shows %v", tool, shown)
		}
	}
}

func TestASkillNeedsAClientThatSaysWhatItLoaded(t *testing.T) {
	for _, more := range []string{`prompt_prefix = "/marked "`, `skill = "marked"`} {
		if _, err := load(t, written(t, strings.Replace(smallPlan, `folder = "control"`, "folder = \"control\"\n"+more, 1), smallTask)); err == nil {
			t.Errorf("%s was accepted", more)
		}
	}
}

func TestASideCanAddASentence(t *testing.T) {
	const sentence = "\n\nKeep every number."
	s := newStage()
	r := recorder(t, s, 1, 100)
	r.Plan.Arms[1].PromptPrefix, r.Plan.Arms[2].PromptSuffix = "Now: ", sentence
	record(t, r)
	want := map[string]string{"none": "do it", "one": "Now: do it", "two": "do it" + sentence}
	for _, box := range s.boxes["agent"] {
		if got := box.Env["PROMPT"]; got != want[box.Env["ARM"]] {
			t.Errorf("%s was asked %q", box.Env["ARM"], got)
		}
	}
	raw, _ := saved(t, r)
	if n := strings.Count(string(raw), `"prompt_suffix": "\n\nKeep every number."`); n != 1 {
		t.Errorf("the recording names the sentence %d times", n)
	}
	before, err := r.Plan.prints()
	if err != nil {
		t.Fatal(err)
	}
	r.Plan.Arms[2].PromptSuffix = sentence + " And every name."
	if after, err := r.Plan.prints(); err != nil || after.work["t"] == before.work["t"] {
		t.Errorf("another sentence is the same work: %v", err)
	}
}

func TestALoadedSkillCountsAsUsed(t *testing.T) {
	rows := []Row{{Arm: "a", Started: new(true)}, {Arm: "a", Started: new(false)}, {Arm: "a", RewrittenChars: 3}, {Arm: "b", Started: new(true)}, {Arm: "a"}}
	if used, of := changedOutput(rows, "a"); used != 2 || of != 4 {
		t.Errorf("%d of %d", used, of)
	}
	s := newStage()
	r := recorder(t, s, 1, 100)
	r.Plan.Arms[1].Skill, r.Plan.Arms[2].Skill = "marked", "marked"
	s.say = func(string, sandbox.Box) ([]string, int) {
		return []string{`{"aibench":"loaded","skill":"marked"}`, goodEnd}, 0
	}
	s.after = map[string][]string{"one": {`{"aibench":"loaded","skill":"other"}`, `{"aibench":"loaded","skill":"marked"}`}, "two": {`{"aibench":"loaded","skill":"other"}`}}
	for _, row := range record(t, r).Sessions {
		if (row.Started == nil) != (row.Arm == "none") || row.Started != nil && *row.Started != (row.Arm == "one") || len(row.SkillsLoaded) != len(s.after[row.Arm]) || row.Wait == nil {
			t.Errorf("%s: %v, waited %v", row.Arm, row.SkillsLoaded, row.Wait)
		}
		if row.WallMS != (3 * time.Second).Milliseconds() {
			t.Errorf("%s: the look into the log counts as time of the session: %d ms", row.Arm, row.WallMS)
		}
	}
}
