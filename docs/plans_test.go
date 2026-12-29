package docs

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

var casesOfPlan = map[string][]string{
	"sessions/README.md":                                  {"sessions/case.toml"},
	"sessions/graphify.md":                                {"sessions/graphify-case.toml"},
	"sessions/graphify-2.md":                              {"sessions/graphify-2-case.toml", "sessions/graphify-2-callers-case.toml"},
	"sessions/reading/README.md":                          {"sessions/reading/cases/*.toml"},
	"sessions/rewrite/README.md":                          {"sessions/rewrite-*-case.toml", "sessions/rewrite/cases/*/case.toml"},
	"sessions/comby-again/README.md":                      {"sessions/comby-again-case.toml"},
	"sessions/holes/README.md":                            {"sessions/holes-case.toml"},
	"sessions/short-replies/README.md":                    {"sessions/short-replies-*-case.toml"},
	"sessions/skills/blast-radius/README.md":              {"sessions/skills/blast-radius/case.toml"},
	"sessions/skills/code-review-and-quality/README.md":   {"sessions/skills/code-review-and-quality/cases/*.toml"},
	"sessions/skills/security-and-hardening/README.md":    {"sessions/skills/security-and-hardening/case.toml"},
	"sessions/skills/unslop/README.md":                    {"sessions/skills/unslop/case.toml"},
	"sessions/overall/README.md":                          {"sessions/overall-case.toml"},
	"sessions/skills/unslop/again/README.md":              {"sessions/skills/unslop/again-case.toml"},
	"sessions/overall-usual-start/README.md":              {"sessions/overall-usual-start-case.toml"},
	"sessions/small-start/README.md":                      {"sessions/small-start-case.toml"},
	"sessions/small-start-again-result/README.md":         {"sessions/small-start-again-case.toml"},
	"sessions/defects/README.md":                          {"sessions/defects-case.toml"},
	"sessions/skills/performance-optimization/README.md":  {"sessions/skills/performance-optimization/work-case.toml"},
	"sessions/skills/typescript-best-practices/README.md": {"sessions/skills/typescript-best-practices/work-case.toml"},
}

var listed = regexp.MustCompile(`(?s)<!-- table: (published) -->\n(.*?)\n?<!-- /table -->`)

type asked struct{ ID, Text string }

type rawRecording struct {
	Tasks map[string]struct {
		Prompt   string
		Requests []asked
	}
	Sessions []struct {
		Arm       string
		ToolCalls int `json:"tool_calls"`
	}
}

func resultsOf(t *testing.T, page string, cases []string) string {
	t.Helper()
	var ids, lines []string
	for _, pattern := range cases {
		files, err := filepath.Glob(filepath.Join(root(t), pattern))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: no case file: %v", pattern, err)
		}
		for _, file := range files {
			var is struct{ ID string }
			if _, err := toml.DecodeFile(file, &is); err != nil || is.ID == "" {
				t.Fatalf("%s: %q, %v", file, is.ID, err)
			}
			ids = append(ids, is.ID)
		}
	}
	var index result.Index
	load(t, "results/index.json", &index)
	for _, c := range index.Cases {
		if slices.Contains(ids, c.ID) {
			line := fmt.Sprintf("- [%s](%sresults/%s.md)", c.Title, strings.Repeat("../", strings.Count(page, "/")), c.ID)
			if c.Harness.Provisional != "" {
				line += ", " + c.Harness.Provisional
			}
			lines = append(lines, line)
		}
	}
	if lines == nil {
		return "Nothing."
	}
	return strings.Join(lines, "\n")
}

func TestTheResultsOfThePagesWithAPlanAreNamed(t *testing.T) {
	for page, cases := range casesOfPlan {
		filled(t, []string{page}, listed, "<!-- table: %s -->\n", "\n<!-- /table -->", map[string]func(*testing.T) string{
			"published": func(t *testing.T) string { t.Helper(); return resultsOf(t, page, cases) },
		})
	}
}

func rawRecordings(t *testing.T) map[string]rawRecording {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "cases/*/recording.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no published recording: %v", err)
	}
	all := map[string]rawRecording{}
	for _, file := range files {
		var is rawRecording
		name := filepath.Base(filepath.Dir(file))
		load(t, path.Join("cases", name, "recording.json"), &is)
		all[name] = is
	}
	return all
}

func TestEveryRequestIsTheOneThatWasRecorded(t *testing.T) {
	now, always := map[string][]asked{}, map[string]string{}
	err := filepath.WalkDir(filepath.Join(root(t), "sessions"), func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.Name() != "requests.toml" && d.Name() != "task.toml" {
			return err
		}
		var is struct {
			Prompt  string
			Request []asked
		}
		_, err = toml.DecodeFile(file, &is)
		job := filepath.Base(filepath.Dir(file))
		if is.Prompt != "" {
			always[job] = strings.TrimSpace(is.Prompt)
		}
		for _, one := range is.Request {
			now[job] = append(now[job], asked{one.ID, strings.TrimSpace(one.Text)})
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, is := range rawRecordings(t) {
		for job, was := range is.Tasks {
			if len(was.Requests) == 0 && (always[job] == "" || strings.TrimSpace(was.Prompt) != always[job]) {
				t.Errorf("%s: the recording does not hold the requests of %s", name, job)
			}
			for _, one := range was.Requests {
				if !slices.Contains(now[job], asked{one.ID, strings.TrimSpace(one.Text)}) {
					t.Errorf("%s: request %s of %s was recorded with another text", name, one.ID, job)
				}
			}
		}
	}
}

func TestNobodyAnsweredWithoutALookIntoTheFolder(t *testing.T) {
	const page = "sessions/reading/README.md"
	all := rawRecordings(t)
	reviews := all["work-difftastic-repo"].Sessions
	for _, one := range reviews {
		if one.ToolCalls == 0 {
			t.Errorf("a session of the side %s answered without a call of a tool", one.Arm)
		}
	}
	if said := fmt.Sprintf("none of the %d sessions ended without a call of a tool", len(reviews)); !strings.Contains(text(t, page), said) {
		t.Errorf("%s has to say %q", page, said)
	}
	for _, name := range []string{"work-ast-grep-repo", "work-yek-repo"} {
		called, sessions := 0, 0
		for _, one := range all[name].Sessions {
			if one.Arm == "agent-alone" {
				sessions++
				called += min(1, one.ToolCalls)
			}
		}
		if said := fmt.Sprintf("all %d sessions of the side `agent-alone` called a tool", sessions); called != sessions || !strings.Contains(text(t, page), said) {
			t.Errorf("%s: %d of %d sessions of agent-alone called a tool, and %s says something else", name, called, sessions, page)
		}
	}
}
