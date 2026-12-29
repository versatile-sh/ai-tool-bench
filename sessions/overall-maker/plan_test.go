package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	whole = "overall"
	usual = "overall-usual-start"
)

// gone is the project of the first test that left during the recording.
var gone = map[string]string{whole: "iris"}

// proven is what the table of each release switches on without a word in the script, where a page counts it.
var proven = map[string][]string{usual: {"graphify.what-breaks", "graphify.how-reaches", "flavors.json", "jq.pasted-json"}}

func both(t *testing.T, check func(t *testing.T, name string)) {
	t.Helper()
	for _, name := range []string{whole, usual} {
		t.Run(name, func(t *testing.T) { check(t, name) })
	}
}

func loaded(t *testing.T, name string) *session.Plan {
	t.Helper()
	p, err := session.Load(t.Context(), "../"+name+".toml", nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func fromJSON(t *testing.T, name string, into any) {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatal(err)
	}
}

func messagesOf(t *testing.T, task session.Task) (messages []Message) {
	t.Helper()
	fromJSON(t, filepath.Join(task.Dir, "check", "facts.json"), &messages)
	return messages
}

func TestEveryProjectHasOneJobOfEachKind(t *testing.T) { both(t, everyProjectHasOneJobOfEachKind) }

func everyProjectHasOneJobOfEachKind(t *testing.T, name string) {
	t.Helper()
	var chosen []Project
	fromJSON(t, filepath.Join("..", name, "chosen.json"), &chosen)
	p, want := loaded(t, name), map[string][]string{}
	for _, one := range chosen {
		if in := p.Inputs[one.Input]; in.URL != "https://github.com/"+one.Name || in.Commit != one.Commit || in.Depth != depth {
			t.Errorf("%s: the plan has %+v", one.Name, in)
		}
		if one.Input == gone[name] {
			continue
		}
		for _, kind := range []string{"code", "change", "data", "page", "commands", "plain"} {
			want[one.Use] = append(want[one.Use], strings.ReplaceAll(one.Input, "_", "-")+"-"+kind)
		}
	}
	if len(chosen) != wanted[name]+pilots || !slices.Equal(p.Sizes["final"].Tasks, want["test"]) || !slices.Equal(p.Sizes["pilot"].Tasks, want["pilot"]) || len(p.Queue) != 6*len(chosen) {
		t.Errorf("%d projects and %d jobs, or the sizes have other jobs than chosen.json", len(chosen), len(p.Queue))
	}
	if p.Sizes["pilot"].MaxTotalUSD+p.Sizes["final"].MaxTotalUSD > 60 || p.Sizes["final"].Runs != 1 || p.Sizes["pilot"].Runs != 1 {
		t.Error("the sizes are others than the page says")
	}
	for _, task := range p.Queue {
		if !strings.HasSuffix(task.ID, "-"+task.Group) || !strings.HasPrefix(task.ID, strings.ReplaceAll(task.Repo, "_", "-")) {
			t.Errorf("%s has the kind %s and the project %s", task.ID, task.Group, task.Repo)
		}
	}
}

func TestEveryPastedFileIsUsedOnceAndGoesToBothSides(t *testing.T) {
	both(t, everyPastedFileIsUsedOnceAndGoesToBothSides)
}

func everyPastedFileIsUsedOnceAndGoesToBothSides(t *testing.T, name string) {
	t.Helper()
	var handed []Handed
	fromJSON(t, filepath.Join("..", name, "handed.json"), &handed)
	p, pasted, projects := loaded(t, name), map[string]string{}, map[string]bool{}
	for _, task := range p.Queue {
		if file := task.Env["PASTED"]; file != "" {
			pasted[file] = task.Group
		} else if task.Group == "data" || task.Group == "page" {
			t.Errorf("%s hands over nothing", task.ID)
		}
	}
	for _, h := range handed {
		in := p.Inputs[h.Input]
		if in.URL != h.URL || in.SHA256 != h.SHA256 || pasted["/inputs/"+h.Input+"/"+h.Input] != h.Kind {
			t.Errorf("%s: %+v is not what the plan or a job has", h.Name, in)
		}
		for _, arm := range p.Arms {
			if !slices.Contains(arm.Inputs, h.Input) {
				t.Errorf("%s does not get %s", arm.Name, h.Input)
			}
		}
		projects[h.Name] = true
	}
	if len(handed) != 2*(wanted[name]+pilots) || len(pasted) != len(handed) || len(projects) != len(handed) {
		t.Errorf("%d files from %d projects in %d jobs", len(handed), len(projects), len(pasted))
	}
}

func TestEveryQuestionStandsInItsMessageWithoutItsAnswer(t *testing.T) {
	both(t, everyQuestionStandsInItsMessageWithoutItsAnswer)
}

func everyQuestionStandsInItsMessageWithoutItsAnswer(t *testing.T, name string) {
	t.Helper()
	named := regexp.MustCompile(`(?i)setsuzoku|graphify|ripgrep|\bjq\b|\bgit (log|grep|ls-files|diff|show)\b|\bfind \.|\brg\b`)
	for _, task := range loaded(t, name).Queue {
		facts, texts := messagesOf(t, task), append([]string{task.Prompt}, task.Then...)
		if len(facts) != len(texts) {
			t.Fatalf("%s: %d messages and %d sets of facts", task.ID, len(texts), len(facts))
		}
		for n, m := range facts {
			if m.To != "" && (!strings.Contains(texts[n], m.From) || !strings.Contains(texts[n], m.To)) {
				t.Errorf("%s does not name both names", task.ID)
			}
			asks := ""
			for i, q := range m.Questions {
				if !strings.Contains(texts[n], fmt.Sprintf("\n%d. %s\n", i+1, q.Ask)) || q.Answer == "" {
					t.Errorf("%s: question %d is not in the message, or it has no answer", task.ID, i+1)
				}
				if len(q.Answer) > 3 && !regexp.MustCompile(`^\d+$`).MatchString(q.Answer) && strings.Contains(asks, q.Answer) {
					t.Errorf("%s: an earlier question gives away %q", task.ID, q.Answer)
				}
				asks += q.Ask
			}
			if words := named.FindString(strings.ReplaceAll(texts[n], "github", "")); words != "" {
				t.Errorf("%s names the command or tool %q", task.ID, words)
			}
		}
	}
}

func TestThePageNamesEveryFunctionThatIsOn(t *testing.T) { both(t, thePageNamesEveryFunctionThatIsOn) }

func thePageNamesEveryFunctionThatIsOn(t *testing.T, name string) {
	t.Helper()
	script, err := os.ReadFile("../" + name + "-side/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join("..", name, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, list, _ := strings.Cut(string(script), "for way in ")
	list, _, _ = strings.Cut(list, "; do")
	on := append(strings.Fields(strings.ReplaceAll(list, "\\", " ")), proven[name]...)
	for _, yes := range regexp.MustCompile(`setsuzoku accept '([^:]+):`).FindAllStringSubmatch(string(script), -1) {
		on = append(on, yes[1])
	}
	for _, way := range on {
		if !strings.Contains(string(page), "`"+way+"`") {
			t.Errorf("the page does not name %s", way)
		}
	}
	_, table, _ := strings.Cut(string(page), " | Functions |")
	table, _, _ = strings.Cut(table, "\n\n")
	if n := len(regexp.MustCompile("`[a-z-]+\\.[a-z-]+`").FindAllString(table, -1)); n != len(on) {
		t.Errorf("the page names %d functions and %d are on", n, len(on))
	}
}

func TestThePlanLeftOnlyTheJobsOfOneProject(t *testing.T) {
	name := whole
	p := loaded(t, name)
	recorded := map[string]int{}
	for _, task := range p.Queue {
		if slices.Contains(p.Sizes["final"].Tasks, task.ID) {
			recorded[task.Group]++
		} else if task.Repo != gone[name] && !slices.Contains(p.Sizes["pilot"].Tasks, task.ID) {
			t.Errorf("%s is in no size", task.ID)
		}
	}
	for kind, n := range recorded {
		if n != wanted[name]-1 {
			t.Errorf("%d jobs of the kind %s", n, kind)
		}
	}
	page, err := os.ReadFile(filepath.Join("..", name, "README.md"))
	if words := fmt.Sprintf("| `final`, as recorded | %d | %d | %d |", wanted[name]-1, len(p.Sizes["final"].Tasks), 2*len(p.Sizes["final"].Tasks)); err != nil || !strings.Contains(string(page), words) {
		t.Errorf("the page does not say %q: %v", words, err)
	}
}

// The second test has programs of its own beside the script that installs them, and they do the same.
func TestBothTestsHandOverInTheSameWay(t *testing.T) {
	for _, file := range []string{"hand-over.sh", "bin/docker", "closed/sitecustomize.py"} {
		first, err := os.ReadFile(filepath.Join("..", whole+"-side", file))
		second, wrong := os.ReadFile(filepath.Join("..", usual+"-side", file))
		if err != nil || wrong != nil || strings.ReplaceAll(string(first), "/"+whole+"-side/", "/"+usual+"-side/") != string(second) {
			t.Errorf("%s is another one: %v %v", file, err, wrong)
		}
	}
}

// The second test asks about projects and pasted files that the first one did not have, and the smaller start is off.
func TestTheSecondTestHasNothingOfTheFirst(t *testing.T) {
	seen := map[string]bool{}
	for _, name := range []string{whole, usual} {
		var chosen []Project
		var handed []Handed
		fromJSON(t, filepath.Join("..", name, "chosen.json"), &chosen)
		fromJSON(t, filepath.Join("..", name, "handed.json"), &handed)
		for _, one := range chosen {
			handed = append(handed, Handed{Name: one.Name})
		}
		for _, one := range handed {
			if key := letters(path.Base(one.Name)); seen[key] {
				t.Errorf("%s is in both tests, or twice in one", one.Name)
			} else {
				seen[key] = true
			}
		}
	}
	for _, arm := range loaded(t, usual).Arms {
		if arm.Env["BEFORE"] != "" || strings.Contains(arm.Install, "claude-short") {
			t.Errorf("the side %s has the smaller start", arm.Name)
		}
	}
	script, err := os.ReadFile("../" + usual + "-side/install.sh")
	if err != nil || strings.Contains(string(script), "claude-short") {
		t.Errorf("the script switches the smaller start on: %v", err)
	}
}

// Everything that can change a verdict is frozen; a new hash needs a new hour and a line in docs/CHANGES.md.
func TestNothingChangedSinceTheHourOfThePage(t *testing.T) { both(t, frozen) }

func frozen(t *testing.T, name string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", name, "FROZEN.txt"))
	if err != nil {
		t.Fatal(err)
	}
	head, list, _ := strings.Cut(string(raw), "\n")
	if !regexp.MustCompile(`^Fixed on \d{4}-\d\d-\d\d at \d\d:\d\d UTC, before any session\.$`).MatchString(head) {
		t.Errorf("the first line is %q", head)
	}
	changed := map[string][]string{
		whole: {"overall-case.toml", "overall.toml", "overall/README.md", "overall/rule.md"},
		usual: {"overall-usual-start/README.md"},
	}[name]
	why := map[string]string{whole: "after 120 sessions: six jobs of iris left.", usual: "after all 288 sessions: the page got its result."}[name]
	again, rest, _ := strings.Cut(list, "\n")
	if list = rest; !regexp.MustCompile(`^Changed on \d{4}-\d\d-\d\d at \d\d:\d\d UTC, ` + regexp.QuoteMeta(why)).MatchString(again) {
		t.Errorf("the second line is %q", again)
	}
	names, before := []string{}, []string(nil)
	for line := range strings.Lines(list) {
		if old, was := strings.CutPrefix(line, "was "); was {
			before = append(before, strings.TrimSpace(old[strings.Index(old, "  "):]))
			continue
		}
		sum, file, _ := strings.Cut(strings.TrimSpace(line), "  ")
		raw, err := os.ReadFile(filepath.Join("..", file))
		if got := sha256.Sum256(raw); err != nil || hex.EncodeToString(got[:]) != sum {
			t.Errorf("%s changed: %v", file, err)
		}
		names = append(names, file)
	}
	if !slices.Equal(before, changed) {
		t.Errorf("the earlier hashes are those of %v", before)
	}
	needed := []string{name + ".toml", name + "-case.toml", "overall-judge/main.go"}
	for _, folder := range []string{name, name + "-side"} {
		err = fs.WalkDir(os.DirFS(".."), folder, func(name string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && entry.Name() != "FROZEN.txt" {
				needed = append(needed, name)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(needed)
	slices.Sort(names)
	if !slices.Equal(names, needed) {
		t.Errorf("%d files are frozen, and %d decide something", len(names), len(needed))
	}
}
