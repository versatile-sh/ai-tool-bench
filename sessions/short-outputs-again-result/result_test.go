// Package result_test counts the published answers of the second test of the short outputs again.
package result_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

const (
	mostLost     = 2
	leastArrived = 31
)

type counted struct {
	Command   string `json:"command"`
	Of        int    `json:"of"`
	Plain     int    `json:"right_plain"`
	Short     int    `json:"right_short"`
	OnlyPlain int    `json:"only_plain"`
	OnlyShort int    `json:"only_short"`
	Arrived   int    `json:"arrived"`
	AsWell    bool   `json:"reads_as_well"`
	Old       int    `json:"right_old"`
	LostToOld int    `json:"only_plain_against_old"`
	OnlyOld   int    `json:"only_old"`
	OldCame   int    `json:"arrived_old"`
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
	words, page := map[string]string{}, read(t, "README.md")
	_, answers, _ := strings.Cut(read(t, "answers.tsv"), "\n")
	for line := range strings.Lines(answers) {
		cells := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if len(cells) != 7 {
			t.Fatalf("%q has %d cells", line, len(cells))
		}
		words[strings.Join(cells[:4], "\t")] = cells[4]
		if cells[4] == "wrong" && !(strings.Contains(page, cells[5]) && strings.Contains(page, cells[6])) {
			t.Errorf("the page does not show this wrong answer: %q", line)
		}
	}
	var result struct {
		Commands []counted `json:"commands"`
	}
	if err := json.Unmarshal([]byte(read(t, "result.json")), &result); err != nil {
		t.Fatal(err)
	}
	of := 0
	for _, told := range result.Commands {
		now := counted{Command: told.Command, Arrived: told.Arrived, OldCame: told.OldCame}
		for key, plain := range words {
			pair, isPlain := strings.CutSuffix(key, "\tplain")
			if !isPlain || strings.Split(key, "\t")[1] != told.Command {
				continue
			}
			before, after, old := plain == "right", words[pair+"\tshort"] == "right", words[pair+"\told"] == "right"
			now.Of++
			now.Plain += one(before)
			now.Short += one(after)
			now.OnlyPlain += one(before && !after)
			now.OnlyShort += one(after && !before)
			now.Old += one(old)
			now.LostToOld += one(before && !old)
			now.OnlyOld += one(old && !before)
		}
		now.AsWell = now.OnlyPlain <= mostLost && now.Arrived >= leastArrived
		if now != told {
			t.Errorf("result.json says %+v, and the answers say %+v", told, now)
		}
		row := fmt.Sprintf("| `%s` | %d of %d | %d of %d | %d | %d | %d of 34 |", now.Command, now.Plain, now.Of, now.Short, now.Of, now.OnlyPlain, now.OnlyShort, now.Arrived)
		if !strings.Contains(page, row) {
			t.Errorf("the page does not have %q", row)
		}
		old := fmt.Sprintf("| `%s` | %d of %d | %d of %d | %d | %d | %d of 34 |", now.Command, now.Plain, now.Of, now.Old, now.Of, now.LostToOld, now.OnlyOld, now.OldCame)
		if !strings.Contains(page, old) {
			t.Errorf("the page does not have %q", old)
		}
		of += now.Of
	}
	if 3*of != len(words) || of != 408 {
		t.Errorf("%d pairs from %d answers", of, len(words))
	}
}

func one(yes bool) int {
	if yes {
		return 1
	}
	return 0
}
