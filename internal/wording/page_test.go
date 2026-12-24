package wording

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const page = "../../docs/HUMAN-REQUESTS.md"

var traits = map[string]string{
	"on one single line": "lines", "on one line": "lines",
	"ends without a full stop, question mark or exclamation mark": "open", "ends without a mark": "open",
	"says I, we, my or our":                             "person",
	"starts with a small letter":                        "small",
	"names a function, a type or another piece of code": "name", "names a piece of code": "name",
	"gives a reason or tells what went wrong": "reason", "gives a reason or an error": "reason",
	"names a file or a folder": "file", "names a file": "file",
	"states a rule (must, never, only, do not, make sure)": "rule", "states a rule": "rule",
	"asks a question":       "question",
	"says please or thanks": "please", "says please": "please",
	"has a typing error or a missing apostrophe": "typo", "typing error": "typo",
	"gives an example": "example", "has a list": "list",
	"asks for tests, or to run them": "tests", "asks for tests": "tests",
	"has pasted code or a log": "pasted", "has a heading": "heading", "has no verb at all": "note",
	"says how the answer must look": "format",
}

func percent(share float64) string {
	if p := 100 * share; p < 0.5 {
		return strconv.FormatFloat(p, 'f', 1, 64)
	}
	return strconv.Itoa(int(math.Round(100 * share)))
}

func TestThePageShowsTheMeasuredNumbers(t *testing.T) {
	raw, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	text, seen, people := string(raw), map[string]int{}, People
	for line := range strings.Lines(text) {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		id, ok := traits[cells[0]]
		if !ok || !strings.HasPrefix(line, "|") {
			continue
		}
		seen[id]++
		if len(cells) == 4 {
			for i, size := range []Size{Short, Middle, Detailed} {
				if want := percent(people.BySize[size][id]); cells[i+1] != want {
					t.Errorf("%s, %s: the page says %s, measured is %s", cells[0], size, cells[i+1], want)
				}
			}
			continue
		}
		if want := percent(people.Shares[id]) + "%"; cells[2] != want {
			t.Errorf("%s: the page says %s, measured is %s", cells[0], cells[2], want)
		}
		if n, err := strconv.Atoi(cells[1]); err == nil && n != int(math.Round(20*people.Shares[id])) {
			t.Errorf("%s: %d of 20 do not fit to %s", cells[0], n, cells[2])
		}
	}
	if len(seen) != len(Marks)-2 {
		t.Errorf("the tables show %d of the %d traits", len(seen), len(Marks))
	}
	for _, want := range []string{
		grouped(people.Typed) + " requests", grouped(people.People) + " people", "**" + grouped(people.Requests) + " requests**",
		fmt.Sprintf("(%s%%, %s%%, %s%%)", percent(people.Sizes[Short]), percent(people.Sizes[Middle]), percent(people.Sizes[Detailed])),
		fmt.Sprintf("| %d | %d | %d | %d | %d | %d | %d |", people.Words[5], people.Words[10], people.Words[25], people.Words[50], people.Words[75], people.Words[90], people.Words[95]),
		"A link stands in " + percent(people.Shares["address"]) + "% of the real requests",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	_, first, _ := strings.Cut(text, "**First word.**")
	first, _, _ = strings.Cut(first, "\n")
	words := regexp.MustCompile(`(\w+) \((\d+)%\)`).FindAllStringSubmatch(first, -1)
	if len(words) < 5 {
		t.Errorf("the page names %d first words with their share", len(words))
	}
	for _, w := range words {
		if want := percent(people.First[strings.ToLower(w[1])]); w[2] != want {
			t.Errorf("%s%% begin with %s, not %s%%", want, w[1], w[2])
		}
	}
}

func grouped(n int) string { return fmt.Sprintf("%d,%03d", n/1000, n%1000) }
