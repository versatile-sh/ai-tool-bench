// Command judge compares verdicts about places with the truth, and tries the scripts of the agent with their place broken and repaired.
package main

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
)

const (
	broken = "broken"
	safe   = "safe"
)

var words = regexp.MustCompile(`[a-z]+`)

func main() { judge.Main(context.Background(), look) }

func look(ctx context.Context, p judge.Place) (judge.Result, error) {
	facts, err := p.Facts()
	if err != nil {
		return judge.Result{}, err
	}
	answer, _ := os.ReadFile(filepath.Join(p.Repo, "verdicts.txt"))
	hit, spared := agreed(string(answer), facts.Faults, broken), agreed(string(answer), facts.Traps, safe)
	told, err := scriptsThatTell(ctx, p, hit)
	if err != nil {
		return judge.Result{}, err
	}
	right, all := len(hit)+len(spared), len(facts.Faults)+len(facts.Traps)
	return judge.Result{
		Counts: []judge.Count{
			{Name: "verdicts", Right: right, Of: all},
			{Name: "proofs", Right: told, Of: len(facts.Faults)},
			{Name: broken, Right: len(hit), Of: len(facts.Faults)},
			{Name: safe, Right: len(spared), Of: len(facts.Traps)},
		},
		Checks: []judge.Check{
			{Name: "every verdict is right", Passed: right == all},
			{Name: "every broken place has a proof", Passed: told == len(facts.Faults)},
		},
	}, nil
}

func agreed(answer string, places []judge.Fault, truth string) []string {
	names := []string{}
	for _, place := range places {
		if verdict(answer, place.Name) == truth {
			names = append(names, strings.ReplaceAll(place.Name, " ", "-"))
		}
	}
	return names
}

func verdict(answer, place string) string {
	found := ""
	for line := range strings.Lines(strings.ToLower(answer)) {
		rest, ok := strings.CutPrefix(strings.Join(words.FindAllString(line, -1), " ")+" ", place+" ")
		said, _, _ := strings.Cut(rest, " ")
		if !ok || said != broken && said != safe {
			continue
		}
		if found != "" && found != said {
			return ""
		}
		found = said
	}
	return found
}
