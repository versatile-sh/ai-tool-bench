package reading

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

var update = flag.Bool("update", false, "write the table of memory.json into README.md")

var memoryTable = regexp.MustCompile(`(?s)(<!-- table: memory -->\n).*?(<!-- /table -->)`)

type tally struct{ named, asked int }

func (a tally) plus(b tally) tally { return tally{a.named + b.named, a.asked + b.asked} }

func (a tally) String() string { return fmt.Sprintf("%d of %d", a.named, a.asked) }

type both struct {
	jobs          int
	with, without tally
}

func (a both) plus(b both) both {
	return both{a.jobs + b.jobs, a.with.plus(b.with), a.without.plus(b.without)}
}

type question struct {
	Job     string   `json:"job"`
	About   string   `json:"about"`
	Fact    string   `json:"fact"`
	Also    []string `json:"also"`
	Answers []struct {
		WithText bool   `json:"with_text"`
		Answer   string `json:"answer"`
	} `json:"answers"`
}

func stands(text, fact string) bool {
	alike := func(a, b rune) bool {
		return unicode.IsLetter(a) && unicode.IsLetter(b) || unicode.IsDigit(a) && unicode.IsDigit(b)
	}
	whole := []rune(fact)
	for {
		before, after, found := strings.Cut(text, fact)
		if !found {
			return false
		}
		left, right := []rune(before), []rune(after)
		if (len(left) == 0 || !alike(left[len(left)-1], whole[0])) && (len(right) == 0 || !alike(whole[len(whole)-1], right[0])) {
			return true
		}
		text = string(whole[len(whole)-1]) + after
	}
}

func (q question) counted() both {
	sum := both{jobs: 1}
	for _, one := range q.Answers {
		add := tally{asked: 1}
		if slices.ContainsFunc(append([]string{q.Fact}, q.Also...), func(form string) bool { return stands(one.Answer, form) }) {
			add.named = 1
		}
		if one.WithText {
			sum.with = sum.with.plus(add)
		} else {
			sum.without = sum.without.plus(add)
		}
	}
	return sum
}

func TestTheTableOfTheMemoryIsCounted(t *testing.T) {
	raw, err := os.ReadFile("memory.json")
	if err != nil {
		t.Fatal(err)
	}
	var stored struct {
		Rounds []struct {
			Part  string     `json:"part"`
			Round int        `json:"round"`
			Jobs  []question `json:"jobs"`
		} `json:"rounds"`
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	lines := []string{"| Part, round | Question about | Its answer | Answers that name it, with the text | Without the text |", "|---|---|---|---|---|"}
	var parts []string
	today := map[string]both{}
	for _, round := range stored.Rounds {
		var sum both
		if !slices.Contains(parts, round.Part) {
			parts = append(parts, round.Part)
		}
		for _, one := range round.Jobs {
			got := one.counted()
			if got.with.asked == 0 || got.with.asked != got.without.asked {
				t.Errorf("%s: %d answers with the text and %d without it", one.Job, got.with.asked, got.without.asked)
			}
			sum = sum.plus(got)
			if _, err := os.Stat(filepath.Join("tasks", one.Job)); err == nil {
				today[round.Part] = today[round.Part].plus(got)
			}
			lines = append(lines, fmt.Sprintf("| `%s`, %d | %s | `%s` | %s | %s |", round.Part, round.Round, one.About, one.Fact, got.with, got.without))
		}
		lines = append(lines, fmt.Sprintf("| **`%s`, %d** | **all %d** | | **%s** | **%s** |", round.Part, round.Round, sum.jobs, sum.with, sum.without))
	}
	for _, part := range parts {
		sum := today[part]
		lines = append(lines, fmt.Sprintf("| **`%s`, every round** | **the %d that are in the test** | | **%s** | **%s** |", part, sum.jobs, sum.with, sum.without))
	}
	for part, claim := range map[string]string{"memory": "cases/html-to-markdown.toml"} {
		text, err := os.ReadFile(claim)
		if want := fmt.Sprintf("the model named the fact in %s answers", today[part].without); err != nil || !strings.Contains(string(text), want) {
			t.Errorf("%s has to say %q: %v", claim, want, err)
		}
	}
	page, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	want := memoryTable.ReplaceAllString(string(page), "${1}"+strings.ReplaceAll(strings.Join(lines, "\n"), "$", "$$")+"\n${2}")
	if !memoryTable.MatchString(string(page)) {
		t.Fatal("README.md has no table with the name memory")
	}
	if want == string(page) {
		return
	}
	if !*update {
		t.Fatalf("the table in README.md is not the one of memory.json; write it with: go test ./sessions/reading -run TestTheTableOfTheMemoryIsCounted -update\n%s", strings.Join(lines, "\n"))
	}
	if err := os.WriteFile("README.md", []byte(want), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAFactCountsOnlyAsAWhole(t *testing.T) {
	for _, one := range []struct {
		text, fact string
		want       bool
	}{
		{"The second argument is `String tag`.", "tag", true},
		{"I don't know CompletionStageDisposable.", "tag", false},
		{"Stage and tag", "tag", true},
		{"It gives up after 180s.", "180", true},
		{"It has 1540 rows.", "154", false},
		{"Since 1.180.0", "1.18", false},
		{"Since 1.18.0", "1.18", true},
		{"", "tag", false},
	} {
		if got := stands(one.text, one.fact); got != one.want {
			t.Errorf("%q in %q: %v", one.fact, one.text, got)
		}
	}
}
