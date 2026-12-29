package docs

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const findings = "docs/FINDINGS.md"

var typical = regexp.MustCompile(`\]\(\.\./(results/[a-z-]+\.json) "(comparisons\[[^"]+\.metrics\.[^"]+)\.geomean_change_pct"\)`)

func stored(t *testing.T, name string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(text(t, name)), &value); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return value
}

func proven(sentence string) string {
	switch {
	case strings.Contains(sentence, "not proven"), strings.Contains(sentence, "No saving is proven"), strings.Contains(sentence, "nothing is proven"):
		return "not proven"
	case strings.Contains(sentence, "proven"):
		return "proven"
	}
	return ""
}

// The word stands in the sentence with the number, in the one behind it or in the one before it.
func TestTheFindingsSayProvenWhereTheResultsDo(t *testing.T) {
	seen := 0
	for _, line := range strings.Split(text(t, findings), "\n") {
		sentences := strings.SplitAfter(line, ". ")
		for i, one := range sentences {
			for _, m := range typical.FindAllStringSubmatch(one, -1) {
				said := proven(one)
				if said == "" && i+1 < len(sentences) {
					said = proven(sentences[i+1])
				}
				if said == "" && i > 0 {
					said = proven(sentences[i-1])
				}
				want := "not proven"
				if verdict, err := find(stored(t, m[1]), m[2]+".says"); err == nil && verdict != nil {
					want = "proven"
				}
				if said != want {
					t.Errorf("%s %s is %s, and the page says %q", m[1], m[2], want, said)
				}
				seen++
			}
		}
	}
	if seen < 15 {
		t.Errorf("only %d changes are on the page", seen)
	}
}

func TestTheFindingsCountTheToolsForSingleTexts(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root(t), "results/*.json"))
	if err != nil {
		t.Fatal(err)
	}
	shorter, lost := map[string]bool{}, map[string]bool{}
	for _, file := range files {
		if name := filepath.Base(file); name == "index.json" || name == "calibration.json" {
			continue
		}
		value := stored(t, "results/"+filepath.Base(file))
		change, err := find(value, "comparisons[0].metrics.tokens.geomean_change_pct")
		if err != nil {
			continue
		}
		tool, err := find(value, "comparisons[0].arm")
		if err != nil {
			t.Fatal(err)
		}
		name := fmt.Sprint(tool)
		shorter[name] = shorter[name] || change.(float64) < 0
		kept, _ := find(value, "comparisons[0].facts_kept")
		wanted, _ := find(value, "comparisons[0].facts_wanted")
		lost[name] = lost[name] || kept != wanted
	}
	less, whole := 0, []string{}
	for name, is := range shorter {
		if is {
			less++
			if !lost[name] {
				whole = append(whole, name)
			}
		}
	}
	slices.Sort(whole)
	if len(shorter) != 10 || less != 9 || fmt.Sprint(whole) != "[flavors toon yek]" {
		t.Errorf("%d tools, %d of them made a text shorter, and without a loss %v", len(shorter), less, whole)
	}
	if says := "Of ten tools that we tried on single texts, nine made them shorter, and only three of these nine, TOON, `yek` and our own `flavors`, lost nothing that we had looked for."; !strings.Contains(text(t, findings), says) {
		t.Errorf("the page no longer says %q", says)
	}
}

type question struct {
	recording, title, tool, size string
	// runs counts the sessions in which the agent used the tool, and loaded says that every session had it from its start.
	runs   *result.ToolRuns
	loaded bool

	Arm, Against, State string
	Main                bool
	Metrics             map[string]struct {
		Change float64     `json:"geomean_change_pct"`
		Range  *[2]float64 `json:"ci95_pct"`
		Says   string
	}
	Outcomes map[string]struct{ Candidate, Reference result.Count }
}

func mainQuestions(t *testing.T) []question {
	t.Helper()
	return slices.DeleteFunc(toolQuestions(t), func(q question) bool { return !q.Main })
}

const ourProgram = "setsuzoku"

// Our program only hands these texts to the agent, so a page names the text and not the program.
var ourWords = []string{"short-replies"}

func toolQuestions(t *testing.T) []question {
	t.Helper()
	var out []question
	for _, one := range everyRecording(t) {
		var is struct {
			Title, Apart string
			Arms         []result.Arm
			Standings    []result.Standing
			Comparisons  []question
		}
		load(t, "results/"+one.name+".json", &is)
		if is.Apart != "" {
			continue
		}
		var found []question
		main := map[string]bool{}
		for _, q := range is.Comparisons {
			q.recording, q.title, q.size = one.name, is.Title, one.part
			for _, arm := range is.Arms {
				if arm.Name == q.Arm && arm.Tool != nil && arm.Tool.Name == ourProgram && slices.Contains(ourWords, arm.Name) {
					q.tool = arm.Name
				}
				if arm.Name == q.Arm && arm.Tool != nil && arm.Tool.Name != ourProgram {
					q.tool, q.runs = arm.Tool.Name, arm.ToolRuns
					q.loaded = one.addOns[arm.Name+" with "+arm.Tool.Name+" "+arm.Tool.Version] == one.ofSide[arm.Name]
				}
			}
			found = append(found, q)
			main[q.tool] = main[q.tool] || q.Main
		}
		base := ""
		for _, side := range is.Standings {
			if side.Role == "baseline" {
				base = side.Arm
			}
		}
		for _, q := range found {
			if q.Main || q.tool != "" && !main[q.tool] && q.Against == base {
				out = append(out, q)
			}
		}
	}
	return out
}

func signed(percent float64) string {
	if percent == 0 {
		return "0.0%"
	}
	return fmt.Sprintf("%+.1f%%", percent)
}

func pasted(t *testing.T) map[string]bool {
	t.Helper()
	var plan struct {
		Arms []struct {
			Name string
			Env  map[string]string
		}
	}
	if _, err := toml.Decode(text(t, "sessions/reading.toml"), &plan); err != nil {
		t.Fatal(err)
	}
	sides := map[string]bool{}
	for _, arm := range plan.Arms {
		sides[arm.Name] = arm.Env["GIVEN"] != ""
	}
	return sides
}

func (q question) used(pasted map[string]bool) string {
	switch {
	case q.runs != nil:
		return fmt.Sprintf("%d of %d", q.runs.Used, q.runs.Of)
	case pasted[q.Arm]:
		return "all, pasted"
	case slices.Contains(ourWords, q.tool):
		return "all, [seen in each saved session](../sessions/" + q.tool + "/README.md)"
	case q.loaded:
		return "all, loaded at the start"
	}
	return "not counted yet"
}

func wholeJobs(t *testing.T) string {
	t.Helper()
	handed := pasted(t)
	lines := []string{"| Test | Tool | Price | Time | Right jobs, with the tool and without | Sessions that used the tool | Size so far |", "|---|---|---|---|---|---|---|"}
	for _, q := range toolQuestions(t) {
		tool := "`" + q.tool + "`"
		if q.Arm == "setsuzoku" {
			tool += ", called by our Setsuzoku"
		}
		row := fmt.Sprintf("| [%s](../results/%s.md) | %s |", q.title, q.recording, tool)
		for _, name := range []string{"cost in dollars", "total time in ms"} {
			is, there := q.Metrics[name]
			bold, span := "", "no range"
			if is.Says != "" {
				bold = "**"
			}
			if is.Range != nil {
				span = signed(is.Range[0]) + " to " + signed(is.Range[1])
			}
			if there {
				row += fmt.Sprintf(" %s%s%s (%s) |", bold, signed(is.Change), bold, span)
			} else {
				row += " not published |"
			}
		}
		var right struct{ Candidate, Reference result.Count }
		for _, metric := range namesOfRight {
			if is, there := q.Outcomes[metric]; there {
				right = is
				break
			}
		}
		lines = append(lines, row+fmt.Sprintf(" %d and %d of %d | %s | %s |", right.Candidate.Passed, right.Reference.Passed, right.Candidate.Total, q.used(handed), q.size))
	}
	return strings.Join(lines, "\n")
}

func tried(t *testing.T) string {
	t.Helper()
	tools := map[string]bool{}
	for _, q := range toolQuestions(t) {
		tools[q.tool] = true
	}
	return fmt.Sprint(len(tools))
}

func unproven(t *testing.T) string {
	t.Helper()
	proven := map[string]bool{}
	for _, q := range toolQuestions(t) {
		proven[q.tool] = proven[q.tool] || q.Metrics["cost in dollars"].Says != ""
	}
	n := 0
	for _, is := range proven {
		if !is {
			n++
		}
	}
	return fmt.Sprint(n)
}

func TestTheFindingsSayWhatTheWholeJobsShow(t *testing.T) {
	sorted := map[string][]string{}
	for _, q := range toolQuestions(t) {
		if q.tool == "" {
			t.Errorf("%s does not name the tool of %s", q.recording, q.Arm)
		}
		if is := q.Metrics["cost in dollars"]; is.Says != "" {
			way := "dearer"
			if is.Change < 0 {
				way = "cheaper"
			}
			sorted[way] = append(sorted[way], q.recording+" "+q.tool)
		}
		if q.State == "saves-quality-held" {
			sorted["held"] = append(sorted["held"], q.tool)
		}
		if is := q.Metrics["cost in dollars"].Range; q.recording == "work-ast-grep-repo" && (is == nil || is[0] <= -2 || q.size != "all") {
			t.Errorf("the pages say that a saving of 2%% does not fit to the complete recording of %s, and its range is %v", q.tool, is)
		}
		if q.Main && q.runs != nil {
			sorted["used"] = append(sorted["used"], fmt.Sprintf("%s %d", q.tool, 100*q.runs.Used/q.runs.Of))
		}
	}
	if is, want := fmt.Sprint(sorted["used"]), "[codemod 78 comby 92 rtk 92 graphify 100 blast-radius 100 code-review-and-quality 100 security-and-hardening 100 unslop 100 ast-grep 16 difftastic 100 esbuild 60]"; is != want {
		t.Errorf("the pages say that the agent hardly used ast-grep and left four other tools unused now and then, and the shares are %s", is)
	}
	delete(sorted, "used")
	perl := "comparisons[arm=markdown,against=no-tags]."
	for path, want := range map[string]string{perl + "metrics.cost in dollars.verdict": "worsens", perl + "outcomes.right answer.verdict": "held"} {
		if is, err := find(stored(t, "results/work-html-to-markdown.json"), path); err != nil || is != want {
			t.Errorf("%s is %v, %v", path, is, err)
		}
	}
	if is := fmt.Sprint(sorted); is != "map[cheaper:[graphify-2 graphify graphify-sessions graphify work-esbuild-paste esbuild work-flavors-confirm flavors work-flavors-confirm toon work-flavors-confirm jq work-flavors-json flavors work-flavors-json toon work-flavors-json jq work-html-to-markdown html-to-markdown work-pasted-log flavors-log work-pasted-log logzip work-saved-forms html-to-markdown work-saved-forms flavors-page work-saved-text html-to-markdown work-saved-text flavors-page work-toon toon work-toon jq work-web-page flavors-page work-web-page html-to-markdown] dearer:[graphify-2 serena graphify-2 tokensave graphify-2-callers serena graphify-2-callers tokensave skill-code-review-and-quality-haiku code-review-and-quality skill-security-and-hardening security-and-hardening skill-unslop unslop work-yek-repo yek] held:[graphify graphify esbuild flavors toon jq flavors toon jq html-to-markdown flavors-log toon jq flavors-page html-to-markdown]]" {
		t.Errorf("the recordings are %s", is)
	}
	for _, says := range []string{
		"tools: nine made the work cheaper (Graphify with its map of the code, and esbuild, html-to-markdown, TOON, our own `flavors` and `jq`, which only takes the spaces out of JSON, when a person pastes the shortened text, for a pasted log logzip and a short form of our own, and for a web page another short form of our own), six made it dearer (`serena` and `tokensave`, which answer questions about code, `yek`, when somebody hands over a whole folder, and three skills, `unslop` for rewriting texts, `security-and-hardening` for finishing a service and `code-review-and-quality` for reviews), and for the other",
		"In at least one test all but logzip are proven to have lost fewer than 10 in 100 right answers, but from [saved pages with form fields](../results/work-saved-forms.md) html-to-markdown gave 20 of 48 right answers, against 48 from the HTML.",
	} {
		if !strings.Contains(text(t, findings), says) {
			t.Errorf("the page no longer says %q", says)
		}
	}
}

func TestTheFindingsSortTheTenCommandsOfRtk(t *testing.T) {
	sorted := map[string][]string{}
	for _, name := range strings.Fields("diff find git-diff git-log git-show git-status grep ls read wc") {
		value := stored(t, "results/rtk-"+name+".json")
		of := func(path string) any {
			is, err := find(value, "comparisons[arm=rtk,against=raw]."+path)
			if err != nil {
				t.Fatalf("rtk-%s: %v", name, err)
			}
			return is
		}
		kind := "lost facts"
		if of("facts_kept") == of("facts_wanted") {
			kind = "shorter and whole"
			if of("metrics.tokens.geomean_change_pct") == 0.0 {
				kind = "the same"
			}
		}
		sorted[kind] = append(sorted[kind], name)
	}
	if is := fmt.Sprint(sorted); is != "map[lost facts:[find git-diff git-log git-show grep ls] shorter and whole:[git-status wc] the same:[diff read]]" {
		t.Errorf("the commands are %s", is)
	}
	for _, says := range []string{
		"Two became shorter and lost nothing: `git status`", ", and `wc -l`,", "Two stayed as they were: `cat` and `diff`.",
		"The other six lost facts: `grep`, `find`, `ls`, `git diff`, `git log` and `git show`.",
	} {
		if !strings.Contains(text(t, findings), says) {
			t.Errorf("the page no longer says %q", says)
		}
	}
}
