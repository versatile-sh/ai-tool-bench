package session

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
)

const (
	smallStart = "../../sessions/small-start.toml"
	emptyPlace = "DeferredToolPlaceholder"
)

type opening struct {
	tools, skills []string
	size          int
}

func openingOf(t *testing.T, seen fakemodel.Seen) (s opening) {
	t.Helper()
	var body struct {
		Tools    []struct{ Name string }
		Messages json.RawMessage
	}
	if err := json.Unmarshal(seen.Body, &body); err != nil {
		t.Fatal(err)
	}
	for _, tool := range body.Tools {
		if tool.Name != emptyPlace {
			s.tools = append(s.tools, tool.Name)
		}
	}
	_, list, _ := strings.Cut(string(body.Messages), `The following skills are available for use with the Skill tool:\n\n- `)
	list, _, _ = strings.Cut(list, `\n\n`)
	if list != "" {
		s.skills = strings.Split(list, `\n- `)
	}
	slices.Sort(s.tools)
	s.size = len(firstBody(t, seen))
	return s
}

func TestTheRealClientStartsSmallerOnTwoSidesOfTheSmallStart(t *testing.T) {
	p := sessionPlan(t, filepath.Base(smallStart))
	smaller(p, "understand-picocolors")
	o := realClient(t, p, look(), nil)
	of := map[string]opening{}
	for _, row := range record(t, o.Recorder).Sessions {
		of[row.Arm] = openingOf(t, o.main(row)[0])
	}
	usual, gentle, four := of["nothing"], of["gentle"], of["four-tools"]
	flags := p.arm("gentle").Flags
	gone := strings.Split(regexp.MustCompile(`--disallowedTools=(\S+)`).FindStringSubmatch(flags)[1], ",")
	var settings struct {
		SkillOverrides map[string]string `json:"skillOverrides"`
	}
	if err := json.Unmarshal([]byte(regexp.MustCompile(`--settings='(.+?)'`).FindStringSubmatch(flags)[1]), &settings); err != nil {
		t.Fatal(err)
	}
	named := slices.Sorted(maps.Keys(settings.SkillOverrides))
	described := []string{}
	for _, skill := range usual.skills {
		name, about, _ := strings.Cut(skill, ": ")
		if about == "" {
			t.Errorf("the skill %s has no description as Claude Code comes", name)
		}
		described = append(described, name)
	}
	slices.Sort(described)
	slices.Sort(gentle.skills)
	if left := slices.Sorted(slices.Values(append(gone, gentle.tools...))); !slices.Equal(left, usual.tools) || len(gone) != 4 {
		t.Errorf("without %v there are the tools %v, and as Claude Code comes %v", gone, gentle.tools, usual.tools)
	}
	if len(named) != 14 || !slices.Equal(named, described) || !slices.Equal(named, gentle.skills) {
		t.Errorf("the flags name the skills %v, Claude Code describes %v, and the gentle side lists %v", named, described, gentle.skills)
	}
	if want := strings.Split(strings.TrimPrefix(p.arm("four-tools").Flags, "--tools="), ","); !slices.Equal(four.tools, want) || four.skills != nil {
		t.Errorf("the side with %v has the tools %v and the skills %v", want, four.tools, four.skills)
	}
	page, err := os.ReadFile("../../sessions/small-start/README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, arm := range p.Arms {
		row := regexp.MustCompile("(?m)^\\| `" + arm.Name + "` \\|.* about (\\d+),000").FindSubmatch(page)
		if row == nil {
			t.Fatalf("the page does not say how large the first request of %s is", arm.Name)
		}
		if says, err := strconv.ParseInt(string(row[1]), 10, 64); err != nil || !near(1000*says, int64(of[arm.Name].size), 1000) {
			t.Errorf("the first request of %s has %d characters, and the page says about %d,000", arm.Name, of[arm.Name].size, says)
		}
	}
	o.clean(t)
}

func bothPrices(rec *Recording) *Recording {
	for i := range rec.Sessions {
		cold := 0.15 - 0.02*float64(i%3)
		warm := cold - 0.05
		rec.Sessions[i].AloneUSD, rec.Sessions[i].CostUSD, rec.Sessions[i].ReportedCostUSD = &cold, &warm, &warm
	}
	return rec
}

func TestTheSmallStartShowsBothPricesOfTheSameSessions(t *testing.T) {
	p := onlyTheFile(t, smallStart)
	rec := bothPrices(madeUp(t, p, p.Sizes["final"]))
	if len(rec.Sessions) != 3*144 {
		t.Fatalf("%d sessions, and the rule of its page is about 144 pairs", len(rec.Sessions))
	}
	c, out, dir := publishAs(t, p, rec, "../../sessions/small-start-case.toml", "final")
	if c.ExpectItems != 41 || len(out.Comparisons) != 2 {
		t.Fatalf("%d jobs, %d comparisons", c.ExpectItems, len(out.Comparisons))
	}
	for i, one := range out.Comparisons {
		cold, _ := one.Metrics.Get("cost in dollars")
		warm, known := one.Metrics.Get("cost right after another session in dollars")
		saved := []string{"-13.3 -20.0", "-26.7 -40.0"}[i]
		if !known || cold.N != 41 || warm.N != 41 || cold.Independent != 16 || fmt.Sprintf("%.1f %.1f", cold.GeomeanChangePct, warm.GeomeanChangePct) != saved {
			t.Errorf("%s: %+v and %+v", one.Arm, cold, warm)
		}
	}
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
	usual := realPlan(t)
	_, _, other := publish(t, usual, madeUp(t, usual, usual.Sizes["normal"]))
	for folder, asked := range map[string]bool{dir: true, other: false} {
		raw, err := os.ReadFile(filepath.Join(folder, MeasuresFile))
		if err != nil || strings.Contains(string(raw), "cost_warm_usd") != asked {
			t.Errorf("%s holds the second price: %t, %v", folder, !asked, err)
		}
	}
}
