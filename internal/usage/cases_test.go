package usage

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
)

func read(t *testing.T, into any, parts ...string) {
	t.Helper()
	dir, err := repo.Root()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(append([]string{dir}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	if text, is := into.(*string); is {
		*text = string(raw)
		return
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatal(err)
	}
}

func chosen(t *testing.T) Counts {
	t.Helper()
	var c Counts
	read(t, &c, "internal", "usage", "commands.json")
	return c
}

func load(t *testing.T, id string) manifest.Case {
	t.Helper()
	dir, err := repo.Root()
	if err != nil {
		t.Fatal(err)
	}
	c, err := manifest.Load(filepath.Join(dir, "cases", id))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func same(t *testing.T, what string, got, want []string) {
	t.Helper()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: %q, not %q", what, got, want)
	}
}

func TestTheCasesSayWhatWasCounted(t *testing.T) {
	counts := chosen(t)
	share := regexp.MustCompile(`(?:and )?([a-z][a-z -]*?) \(?(\d+)%`)
	for id, shares := range map[string]int{"rtk-commands": 19, "rtk-scale": 10, "rtk-promises": 0} {
		c := load(t, id)
		if c.Harness.Sessions != counts.Sessions || !strings.Contains(c.Harness.Tasks, "8,880 public sessions") {
			t.Errorf("%s rests on %d sessions, and %d were counted", id, c.Harness.Sessions, counts.Sessions)
		}
		_, list, _ := strings.Cut(c.Harness.Tasks, "Share of the sessions:")
		found := share.FindAllStringSubmatch(list, -1)
		if len(found) != shares {
			t.Errorf("%s names the share of %d commands, not %d", id, len(found), shares)
		}
		for _, one := range found {
			if got := math.Round(100 * float64(counts.Commands[one[1]]) / float64(counts.Sessions)); strconv.Itoa(int(got)) != one[2] {
				t.Errorf("%s says %s of %q, and %.0f%% was counted", id, one[2], one[1], got)
			}
		}
	}
}

func grouped(n int) string {
	if n < 1000 {
		return strconv.Itoa(n)
	}
	return fmt.Sprintf("%d,%03d", n/1000, n%1000)
}

func TestTheCasesQuoteTheRightCounts(t *testing.T) {
	c := chosen(t)
	most, fewest := slices.Max(slices.Collect(maps.Values(c.Pipes))), slices.Min(slices.Collect(maps.Values(c.Pipes)))
	tasks, limits := load(t, "rtk-promises").Harness.Tasks, load(t, "rtk-commands").Limits
	for sentence, text := range map[string]string{
		fmt.Sprintf("%d pipes, from grep into head (%s sessions) to grep into cat (%d)", len(c.Pipes), grouped(c.Pipes["grep | head"]), c.Pipes["grep | cat"]):                                                                        tasks,
		fmt.Sprintf("from a grep that finds nothing (%s sessions) to a git diff of a file that does not exist (%d)", grouped(c.Failures["grep: exit 1: prints nothing"]), c.Failures["git diff: exit 128: unknown revision or path"]): tasks,
		fmt.Sprintf("a grep that finds something and still ends with 2 (%d sessions), and a grep whose pattern is broken (%d)", c.Failures["grep: exit 2: other"], c.Failures["grep: exit 2: bad pattern"]):                           tasks,
		fmt.Sprintf("%.0f%% of the runs of such commands end in head or tail", 100*float64(c.Cut)/float64(c.Looks)):                                                                                                                   limits,
	} {
		if !strings.Contains(text, sentence) {
			t.Errorf("no case says %q", sentence)
		}
	}
	if c.Pipes["grep | head"] != most || c.Pipes["grep | cat"] != fewest {
		t.Errorf("the most frequent pipe has %d sessions and the rarest %d", most, fewest)
	}
}

func last(pipelines [][]string) []string { return pipelines[len(pipelines)-1] }

func TestEveryKindOfCommandAndEveryPipeIsAsked(t *testing.T) {
	counts := chosen(t)
	asked := map[string]bool{}
	for _, item := range load(t, "rtk-commands").Items {
		name, _ := Name(last(Pipelines(item.Fields["raw"]))[0])
		asked[name] = true
	}
	same(t, "kinds of command", slices.Collect(maps.Keys(asked)), slices.Clone(looks))
	for _, name := range looks {
		if counts.Commands[name] == 0 {
			t.Errorf("%s is asked and was not chosen", name)
		}
	}
	pipes := []string{"git log | head"}
	for _, item := range load(t, "rtk-promises").Items {
		if parts := last(Pipelines(item.Fields["raw"])); strings.HasPrefix(item.Group, "pipes") {
			first, _ := Name(parts[0])
			reader, _ := Name(parts[1])
			pipes = append(pipes, first+" | "+reader)
		}
	}
	same(t, "pipes", pipes, slices.Collect(maps.Keys(counts.Pipes)))
}

var notAsked = map[string]string{
	"ls: exit 0: total N":           "the normal result of ls -l",
	"diff: exit 1: prints a result": "the normal result of diff for two different files",
	"find: exit 0: find: warning: you have specified the global option -maxdept": "asked, but find warns only at a terminal, as the case says",
}

func TestEveryWayToEndIsAsked(t *testing.T) {
	var stored struct {
		Items []struct {
			ID, Group string
			Commands  map[string]string
			Codes     map[string]int `json:"exit_codes"`
		}
	}
	read(t, &stored, "results", "rtk-promises.json")
	ends := slices.Collect(maps.Keys(notAsked))
	for _, item := range stored.Items {
		if item.Group != "commands without a normal result" {
			continue
		}
		var printed string
		read(t, &printed, "results", "evidence", "rtk-promises", item.ID+".raw.txt")
		kind, ok := alone(Pipelines(item.Commands["raw"]))
		if !ok {
			t.Errorf("%s is no single command: %s", item.ID, item.Commands["raw"])
			continue
		}
		code := item.Codes["raw"]
		a := answer{text: printed, plain: true, code: &code}
		if way, failed := failure(kind, a, nil); failed {
			ends = append(ends, way)
			continue
		}
		said := quiet(kind, a, nil)
		if item.ID == "find-option-order" && len(said) == 0 {
			continue
		}
		if len(said) != 1 {
			t.Errorf("%s ends in %d ways: %q", item.ID, len(said), said)
		}
		ends = append(ends, said...)
	}
	counts := chosen(t)
	same(t, "endings", ends, slices.Concat(slices.Collect(maps.Keys(counts.Failures)), slices.Collect(maps.Keys(counts.Quiet))))
}
