package session

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const beforeEachSkill = "Base directory for this skill: "

var skillLogs = map[string]string{
	"claude-code": `grep -rhoE '` + beforeEachSkill + `[^"\\]+' ~/.claude/projects 2>/dev/null | sort -u | sed 's|.*/|{"aibench":"loaded","skill":"|; s|$|"}|'` + "\n",
}

func (p *Plan) sayLoaded(arm Arm) string {
	if arm.Skill == "" {
		return ""
	}
	return skillLogs[p.Adapter]
}

func loadedSkill(raw []byte) (name string, ok bool) {
	var line struct {
		What  string `json:"aibench"`
		Skill string `json:"skill"`
	}
	err := json.Unmarshal(raw, &line)
	return line.Skill, err == nil && line.What == "loaded"
}

func (p *Plan) validateSkill(arm Arm) error {
	switch {
	case arm.Skill == "" && strings.HasPrefix(arm.PromptPrefix, "/"):
		return fmt.Errorf("arm %s starts a skill by its name, so it needs skill", arm.Name)
	case arm.Skill != "" && skillLogs[p.Adapter] == "":
		return fmt.Errorf("arm %s has a skill, and the adapter %s cannot say whether it was loaded", arm.Name, p.Adapter)
	}
	return nil
}

func (p *Plan) judges() []string {
	if p.Judge == "" {
		return nil
	}
	root, err := repo.Root()
	if err != nil {
		root = "."
	}
	return []string{filepath.Join(p.Dir, p.Judge), filepath.Join(root, "internal", "judge")}
}

func (p *Plan) compiled(ctx context.Context) (string, error) {
	source, err := hashOf(nil, p.judges())
	if err != nil {
		return "", err
	}
	folder, err := filepath.Abs(filepath.Join(p.Dir, p.Judge))
	if err != nil {
		return "", err
	}
	return inputs.Keep("judge", source, func(into string) error {
		return repo.Build(ctx, folder, filepath.Join(into, "judge"))
	})
}

func (m *Measures) count(counts []Count) {
	for _, c := range counts {
		if m.Counts == nil {
			m.Counts = map[string]*float64{}
		}
		m.Counts[c.Name+"_pct"], m.Counts[c.Name+"_count"] = share(c.Right, c.Of), new(float64(c.Right))
	}
}

func onlyCompared(rows []Measures, declared string) error {
	var c struct{ Metrics []struct{ Field string } }
	if _, err := toml.Decode(declared, &c); err != nil {
		return err
	}
	for _, row := range rows {
		maps.DeleteFunc(row.Counts, func(field string, _ *float64) bool {
			return !slices.ContainsFunc(c.Metrics, func(m struct{ Field string }) bool { return m.Field == field })
		})
	}
	return nil
}

// MarshalJSON puts the counts of a judge beside the other fields, so that a case can name each of them as a metric.
func (m Measures) MarshalJSON() ([]byte, error) {
	type plain Measures
	row, err := result.JSON(plain(m))
	if err != nil || len(m.Counts) == 0 {
		return row, err
	}
	counts, err := result.JSON(m.Counts)
	if err != nil {
		return nil, err
	}
	fields := strings.TrimSuffix(strings.TrimSpace(string(row)), "}")
	return []byte(fields + "," + strings.TrimPrefix(string(counts), "{")), nil
}
