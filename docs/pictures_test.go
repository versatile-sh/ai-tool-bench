package docs

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const picturesOfTheReadme = "docs/assets/src/readme.assets.json"

type picture struct {
	Slug, Label string
	Rows        []struct {
		Bar   *struct{ Title string }
		Nodes []struct{ Title string }
	}
	Columns []struct {
		Nodes []struct {
			ID, Title, Sub string
			Rows           [][]string
		}
	}
}

func pictureOf(t *testing.T, slug string) picture {
	t.Helper()
	var all struct{ Diagrams []picture }
	if err := json.Unmarshal([]byte(text(t, picturesOfTheReadme)), &all); err != nil {
		t.Fatal(err)
	}
	for _, one := range all.Diagrams {
		if one.Slug == slug {
			return one
		}
	}
	t.Fatalf("%s has no picture %q", picturesOfTheReadme, slug)
	return picture{}
}

func (p picture) box(t *testing.T, id string) (title, sub string, rows [][]string) {
	t.Helper()
	for _, column := range p.Columns {
		for _, node := range column.Nodes {
			if node.ID == id {
				return node.Title, node.Sub, node.Rows
			}
		}
	}
	t.Fatalf("the picture %q has no box %q", p.Slug, id)
	return "", "", nil
}

// The picture of the README tells one real job, so its request and its numbers are those of the recording.
func TestThePictureOfTheReadmeTellsARealJob(t *testing.T) {
	const project, without, with = "gjson", "agent-alone", "ast-grep-outline"
	how := pictureOf(t, "how")

	var rows []struct {
		Library, Arm string
		Correct      bool
		Cost         float64 `json:"cost_usd"`
		Waiting      float64 `json:"phase_waiting_ms"`
		Working      float64 `json:"phase_working_ms"`
		Thinking     float64 `json:"thinking_tokens"`
		Requests     float64
	}
	if err := json.Unmarshal([]byte(text(t, "cases/work-ast-grep-repo/measures.json")), &rows); err != nil {
		t.Fatal(err)
	}
	type sums struct{ runs, right, cost, wait, think, requests float64 }
	of := map[string]*sums{without: {}, with: {}}
	projects := map[string]bool{}
	for _, row := range rows {
		projects[row.Library] = true
		one, there := of[row.Arm]
		if !there || row.Library != project {
			continue
		}
		one.runs++
		if row.Correct {
			one.right++
		}
		one.cost, one.wait, one.think, one.requests = one.cost+row.Cost, one.wait+row.Waiting+row.Working, one.think+row.Thinking, one.requests+row.Requests
	}
	a, b := of[without], of[with]
	want := [][]string{
		{"right", fmt.Sprintf("%.0f → %.0f of %.0f", a.right, b.right, b.runs)},
		{"price", fmt.Sprintf("$%.3f → $%.3f", a.cost/a.runs, b.cost/b.runs)},
		{"wait", fmt.Sprintf("%.1f → %.1f s", a.wait/a.runs/1000, b.wait/b.runs/1000)},
		{"reasoning", fmt.Sprintf("%.0f → %.0f tokens", a.think/a.runs, b.think/b.runs)},
		{"requests", fmt.Sprintf("%.0f → %.0f", a.requests/a.runs, b.requests/b.runs)},
	}
	if _, _, got := how.box(t, "read"); !slices.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Errorf("the picture says %q, and the recording %q", got, want)
	}
	if title, _, _ := how.box(t, "all"); title != fmt.Sprintf("%d projects, %.0f times each", len(projects), a.runs) {
		t.Errorf("the picture says %q for %d projects with %.0f runs", title, len(projects), a.runs)
	}
	says := fmt.Sprintf("%.1f%% cheaper in this project, %.1f%% more expensive in a typical one", 100*(1-b.cost/a.cost), typicalChange(t, with, without))
	if _, sub, _ := how.box(t, "verdict"); sub != says {
		t.Errorf("the picture says %q, and the recording %q", sub, says)
	}

	asked, _, _ := how.box(t, "ask")
	requests, err := filepath.Glob(filepath.Join(root(t), "sessions/reading/tasks/*gjson*/requests.toml"))
	if err != nil || len(requests) == 0 {
		t.Fatalf("no requests about %s: %v", project, err)
	}
	if !slices.ContainsFunc(requests, func(file string) bool {
		name, _ := filepath.Rel(root(t), file)
		return strings.Contains(text(t, name), strings.Trim(asked, "“”"))
	}) {
		t.Errorf("nobody asked %q in the recording", asked)
	}
}

func typicalChange(t *testing.T, arm, against string) float64 {
	t.Helper()
	var result struct {
		Comparisons []struct {
			Arm, Against string
			Metrics      map[string]struct {
				Typical float64 `json:"geomean_change_pct"`
			}
		}
	}
	if err := json.Unmarshal([]byte(text(t, "results/work-ast-grep-repo.json")), &result); err != nil {
		t.Fatal(err)
	}
	for _, one := range result.Comparisons {
		if one.Arm == arm && one.Against == against {
			return one.Metrics["cost in dollars"].Typical
		}
	}
	t.Fatalf("no comparison of %s with %s", arm, against)
	return 0
}

// Who cannot see the pictures reads the same words that stand in their source.
func TestTheReadmeTellsThePicturesInWords(t *testing.T) {
	for _, slug := range []string{"how", "system"} {
		if !strings.Contains(text(t, "README.md"), `alt="`+pictureOf(t, slug).Label+`"`) {
			t.Errorf("the text of the picture %q in README.md is not the one in %s", slug, picturesOfTheReadme)
		}
	}
}

func TestThePictureOfTheSystemNamesWhatExists(t *testing.T) {
	var titles []string
	for _, row := range pictureOf(t, "system").Rows {
		if row.Bar != nil {
			titles = append(titles, row.Bar.Title)
		}
		for _, node := range row.Nodes {
			titles = append(titles, node.Title)
		}
	}
	if len(titles) == 0 {
		t.Fatal("the picture \"system\" has no box")
	}
	for _, title := range titles {
		for name := range strings.SplitSeq(title, ", ") {
			if name == "docs/site/" {
				continue
			}
			if name == "README" {
				name = "README.md"
			}
			if found, _ := filepath.Glob(filepath.Join(root(t), name)); len(found) == 0 {
				t.Errorf("the picture shows %s, and there is none", name)
			}
		}
	}
}
