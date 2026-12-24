// Package reading proves the texts that the sides of a part hand over, before any session is recorded.
package reading

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/measure"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

var (
	tags   = regexp.MustCompile(`(?s)<(script|style)\b.*?</(script|style)>|<[^>]*>`)
	marks  = regexp.MustCompile("[`*\\\\]")
	spaces = regexp.MustCompile(`[\s\x{a0}]+`)
	heads  = regexp.MustCompile(`(?m)\[(\d+)\]\{[^\n]*\}:$`)
)

func TestMain(m *testing.M) {
	sandbox.Limit(1)
	os.Exit(m.Run())
}

func chosen(t *testing.T, part string) *session.Plan {
	t.Helper()
	if testing.Short() {
		t.Skip("needs containers and pinned downloads")
	}
	if err := sandbox.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	p, err := session.Load(t.Context(), filepath.Join("..", "reading.toml"), inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Choose(part); err != nil {
		t.Fatal(err)
	}
	return p
}

func plain(text string) string {
	text = html.UnescapeString(tags.ReplaceAllString(text, ""))
	return spaces.ReplaceAllString(marks.ReplaceAllString(text, ""), " ")
}

func fetched(t *testing.T, p *session.Plan, name string) string {
	t.Helper()
	dir, err := inputs.Fetch(t.Context(), name, p.Inputs[name].Pin())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func changed(t *testing.T, task session.Task) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(task.Dir, "start.patch"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

func workspace(t *testing.T, p *session.Plan, task session.Task) string {
	t.Helper()
	dir := t.TempDir()
	if err := p.Workspace(t.Context(), session.Containers, nil, fetched(t, p, task.Repo), dir); err != nil {
		t.Fatal(err)
	}
	if !changed(t, task) {
		return dir
	}
	patch, err := filepath.Abs(filepath.Join(task.Dir, "start.patch"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), "git", "-C", filepath.Join(dir, "repo"), "apply", patch).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return dir
}

func given(t *testing.T, p *session.Plan, arm session.Arm, task session.Task, dir string) string {
	t.Helper()
	box := sandbox.Box{Work: dir, Inputs: map[string]string{}, Path: arm.Path, Env: task.Env}
	for _, name := range arm.Inputs {
		box.Inputs[name] = fetched(t, p, name)
	}
	out := []string{}
	code, err := session.Containers(t.Context(), box, "set -e\ncd /work/repo\n( "+arm.Install+"\n) >&2\ncat ~/given.txt", func(_ time.Duration, raw []byte) { out = append(out, string(raw)) })
	if err != nil || code != 0 {
		t.Fatalf("%s ended with exit code %d: %v", arm.Name, code, err)
	}
	return strings.Join(out, "\n")
}

type fact struct {
	From struct {
		Is string `json:"is"`
	} `json:"from"`
	Needs []string `json:"needs"`
	Old   []string `json:"old"`
	Kept  []struct {
		Text string `json:"text"`
		Why  string `json:"why"`
	} `json:"kept"`
	Right []string `json:"right"`
}

func factOf(t *testing.T, task session.Task) (is fact) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(task.Dir, "proof.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &is); err != nil || is.From.Is == "" || len(is.Needs) == 0 || len(is.Right) == 0 {
		t.Fatalf("%v: %q, needs %q", err, is.From.Is, is.Needs)
	}
	if changed(t, task) == (len(is.Old) == 0) {
		t.Fatalf("a changed fact has old forms and a published one has none, here %q", is.Old)
	}
	return is
}

func (is fact) excused(around string) bool {
	for _, kept := range is.Kept {
		if text := plain(kept.Text); kept.Why != "" && (strings.Contains(around, text) || strings.Contains(plain(around), text)) {
			return true
		}
	}
	return false
}

func (is fact) prove(t *testing.T, side, text string) {
	t.Helper()
	words := plain(text)
	for _, pattern := range is.Needs {
		if !regexp.MustCompile(pattern).MatchString(words) {
			t.Errorf("%s: no %q in the text", side, pattern)
		}
	}
	for _, form := range is.Old {
		for _, text := range []string{text, words} {
			for _, at := range regexp.MustCompile(form).FindAllStringIndex(text, -1) {
				if around := text[max(0, at[0]-160):min(len(text), at[1]+80)]; !is.excused(around) {
					t.Errorf("%s still says %q, which contradicts the planted fact: %q", side, text[at[0]:at[1]], around)
				}
			}
		}
	}
}

func (is fact) wasThere(t *testing.T, published string, task session.Task) {
	t.Helper()
	for _, form := range is.Old {
		find := regexp.MustCompile(form)
		if !find.MatchString(published) && !find.MatchString(plain(published)) {
			t.Errorf("the published source never says %q", form)
		}
		for _, asked := range task.Requests {
			if find.MatchString(asked.Text) {
				t.Errorf("request %s says the old value %q", asked.ID, form)
			}
		}
	}
}

func shape(published, toon string) string {
	kind, rows, found := "nested", 0, heads.FindAllStringSubmatch(toon, -1)
	for _, head := range found {
		n, _ := strconv.Atoi(head[1])
		if rows += n; n > 1 {
			kind = "tables inside other data"
		}
	}
	if lines := strings.Count(strings.TrimSpace(toon), "\n") + 1; len(found) == 1 && 10*rows > 9*lines {
		kind = "one flat table"
	}
	size := strconv.Itoa(utf8.RuneCountInString(published))
	return fmt.Sprintf("| %s | %s,%s | %d | %d |", kind, size[:len(size)-3], size[len(size)-3:], len(found), rows)
}

// A fact must reach every side. Only a converter of pages may lose a published one: that is a result, and the log says so.
func TestEverySideHandsOverWhatTheJobNeeds(t *testing.T) {
	page, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"html-to-markdown", "toon"} {
		p := chosen(t, part)
		total, sources, lost := map[string]int{}, map[string]bool{}, []string{}
		for _, task := range p.Queue {
			sources[task.Repo] = true
			t.Run(task.ID, func(t *testing.T) {
				raw, err := os.ReadFile(filepath.Join(fetched(t, p, task.Repo), task.Repo))
				if err != nil {
					t.Fatal(err)
				}
				is, dir, size := factOf(t, task), workspace(t, p, task), map[string]int{}
				is.wasThere(t, string(raw), task)
				for _, arm := range p.Arms {
					text := given(t, p, arm, task, dir)
					size[arm.Name] = measure.Tokens(text, "o200k_base")
					total[arm.Name] += size[arm.Name]
					if row := shape(string(raw), text); arm.Name == "toon" && !strings.Contains(string(page), row) {
						t.Errorf("the table of README.md has no row with %q", row)
					}
					if part == "toon" || changed(t, task) || arm.Role == "baseline" {
						is.prove(t, arm.Name, text)
					} else if !strings.Contains(plain(text), is.From.Is) {
						lost = append(lost, task.ID+" on "+arm.Name)
					}
				}
				t.Logf("tokens %v", size)
			})
		}
		slices.Sort(lost)
		t.Logf("%s: %d jobs from %d sources, tokens %v, facts lost by a tool: %q", part, len(p.Queue), len(sources), total, lost)
		if want := map[string]int{"html-to-markdown": 11, "toon": 13}[part]; len(p.Queue) != want || len(sources) != want {
			t.Errorf("%s needs %d jobs, each from a source of its own", part, want)
		}
	}
}
