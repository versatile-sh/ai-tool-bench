// Package result_test counts the published answers of the test of the short forms of searches, commits, paths and joined lines.
package result_test

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	mostLost     = 2
	leastArrived = 31
	pairsOfAKind = 102
)

type counted struct {
	Kind      string `json:"kind"`
	Of        int    `json:"of"`
	Plain     int    `json:"right_plain"`
	Short     int    `json:"right_short"`
	OnlyPlain int    `json:"only_plain"`
	OnlyShort int    `json:"only_short"`
	Arrived   int    `json:"arrived"`
	AsWell    bool   `json:"reads_as_well"`
}

type result struct {
	Refusal struct {
		Project string   `json:"project"`
		Kinds   []string `json:"kinds"`
		PerSide int      `json:"answers_per_side"`
	} `json:"refusal"`
	Kinds    []counted `json:"kinds"`
	Commands []counted `json:"commands"`
}

func read(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestTheCountsAndThePageComeFromTheAnswers(t *testing.T) {
	words, unanswered, page := map[string]string{}, map[string]int{}, read(t, "README.md")
	var told result
	if err := json.Unmarshal([]byte(read(t, "result.json")), &told); err != nil {
		t.Fatal(err)
	}
	_, answers, _ := strings.Cut(read(t, "answers.tsv"), "\n")
	for line := range strings.Lines(answers) {
		cells := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if len(cells) != 8 {
			t.Fatalf("%q has %d cells", line, len(cells))
		}
		words[strings.Join([]string{cells[1], cells[0], cells[3], cells[4]}, "\t")] = cells[5]
		refused := strings.HasPrefix(cells[7], "(no answer")
		if refused {
			unanswered[cells[1]+" "+cells[4]]++
		}
		if cells[5] == "wrong" && !(refused && cells[0] == told.Refusal.Project) {
			t.Errorf("the page does not explain this wrong answer: %q", line)
		}
	}
	for _, kind := range told.Refusal.Kinds {
		for _, side := range []string{"plain", "short"} {
			if unanswered[kind+" "+side] != 3 {
				t.Errorf("%s %s has %d answers that are missing", kind, side, unanswered[kind+" "+side])
			}
		}
	}
	if len(unanswered) != 2*len(told.Refusal.Kinds) || told.Refusal.PerSide != 3*len(told.Refusal.Kinds) {
		t.Errorf("the refusal in result.json is not the one in the answers: %v", unanswered)
	}
	for _, told := range told.Kinds {
		now := counted{Kind: told.Kind, Arrived: told.Arrived}
		for key, plain := range words {
			pair, isPlain := strings.CutSuffix(key, "\tplain")
			if !isPlain || !strings.HasPrefix(key, told.Kind+"\t") {
				continue
			}
			before, after := plain == "right", words[pair+"\tshort"] == "right"
			now.Of++
			now.Plain += one(before)
			now.Short += one(after)
			now.OnlyPlain += one(before && !after)
			now.OnlyShort += one(after && !before)
		}
		now.AsWell = now.OnlyPlain <= mostLost && now.Arrived >= leastArrived
		if now != told || now.Of != pairsOfAKind {
			t.Errorf("result.json says %+v, and the answers say %+v", told, now)
		}
		row := fmt.Sprintf("| %d of %d | %d of %d | %d | %d | %d of 34 |", now.Plain, now.Of, now.Short, now.Of, now.OnlyPlain, now.OnlyShort, now.Arrived)
		if !slices.ContainsFunc(strings.Split(page, "\n"), func(line string) bool {
			return strings.HasPrefix(line, "| "+now.Kind+" |") && strings.Contains(line, row)
		}) {
			t.Errorf("the page does not have the row of %s with %q", now.Kind, row)
		}
	}
	for _, command := range told.Commands {
		if !slices.Contains(told.Kinds, command) {
			t.Errorf("a command does not have the counts of its kind: %+v", command)
		}
	}
	if len(words) != 2*len(told.Kinds)*pairsOfAKind {
		t.Errorf("%d answers", len(words))
	}
}

func one(yes bool) int {
	if yes {
		return 1
	}
	return 0
}
