package docs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/ceiling"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

type shorter struct{ way, test, arm string }

var ways = map[string]shorter{
	"grep":       {"git grep -n --heading", "rtk-grep", "expert-flags"},
	"ls":         {"ls -R", "rtk-ls", "expert-flags"},
	"find":       {"find -printf", "rtk-find", "expert-flags"},
	"git status": {"git status -sb", "rtk-git-status", "expert-flags"},
	"git diff":   {"git diff -U0", "rtk-git-diff", "expert-flags"},
	"git show":   {"git show -U0 --format", "rtk-git-show", "expert-flags"},
	"git log":    {"git log --format", "rtk-git-log", "expert-flags"},
	"wc":         {"wc -l < file", "rtk-wc", "expert-flags"},
	"jq":         {"jq -c", "toon-json", "jq-compact"},
}

const (
	usualJobs     = "agent-sessions"
	wholeJobsFile = "docs/whole-jobs.json"
)

var kinds = map[string]string{
	usualJobs:              "repairs, features and questions, for no command in particular",
	"work-difftastic-repo": "made for `git diff`",
	"work-esbuild-repo":    "made for reading JavaScript",
	"work-ast-grep-repo":   "made for finding definitions",
	"work-yek-repo":        "made for questions about a folder",
}

type shares struct {
	ReadPct float64    `json:"read_pct"`
	MostPct float64    `json:"most_pct"`
	Parts   priceParts `json:"parts"`
}

type atMost struct {
	Test     string `json:"test"`
	Usual    bool   `json:"usual,omitempty"`
	Jobs     string `json:"jobs"`
	Sessions int    `json:"sessions"`
	shares
	Without []without `json:"without_a_way"`
	Gift    shares    `json:"with_gift"`
}

type without struct {
	Command string  `json:"command"`
	Pct     float64 `json:"pct"`
}

type found struct {
	sessions               int
	price, gift, read      float64
	most, mostWithGift     float64
	calls, reached         map[string]int
	share, reachable, less map[string]float64
}

func paired(t *testing.T, test, arm, against, metric string) result.Paired {
	t.Helper()
	var stored result.Result
	load(t, "results/"+test+".json", &stored)
	at := slices.IndexFunc(stored.Comparisons, func(c result.Comparison) bool { return c.Arm == arm && c.Against == against })
	if at < 0 {
		t.Fatalf("%s does not compare %s with %s", test, arm, against)
	}
	is, ok := stored.Comparisons[at].Metrics.Get(metric)
	if !ok || is.CI95Pct == nil {
		t.Fatalf("%s has no range for %s", test, metric)
	}
	return is
}

func counts(t *testing.T) (names []string, all map[string]found) {
	t.Helper()
	var stored []ceiling.Recording
	load(t, ceiling.File, &stored)
	saves := map[string]float64{}
	for function, way := range ways {
		saves[function] = -paired(t, way.test, way.arm, "raw", "tokens").GeomeanChangePct / 100
	}
	all = map[string]found{}
	for _, one := range stored {
		is := found{sessions: len(one.Sessions), calls: map[string]int{}, reached: map[string]int{}, share: map[string]float64{}, reachable: map[string]float64{}, less: map[string]float64{}}
		for _, s := range one.Sessions {
			is.price, is.gift, is.read = is.price+s.PriceUSD, is.gift+s.GiftUSD, is.read+s.ReadUSD
		}
		for _, s := range one.Sessions {
			for function, use := range s.Functions {
				is.calls[function] += use.Calls
				is.reached[function] += use.Reached
				is.share[function] += 100 * use.USD / is.price
				is.less[function] += 100 * use.ReachedUSD * saves[function] / is.price
				is.most += 100 * use.ReachedUSD * saves[function] / is.price
				is.mostWithGift += 100 * use.ReachedUSD * saves[function] / is.gift
			}
		}
		names, all[one.Case] = append(names, one.Case), is
	}
	return names, all
}

func ceilingTable(t *testing.T) string {
	t.Helper()
	_, all := counts(t)
	is := all[usualJobs]
	each := func(n int) string { return fmt.Sprintf("%.2f", float64(n)/float64(is.sessions)) }
	rows := slices.Clone(ceiling.Functions)
	slices.SortStableFunc(rows, func(a, b string) int { return compare(is.share[b], is.share[a], a, b) })
	out := []string{
		"| Command | Calls in one job | Share of the price, at most | The shorter way | Calls that it would change | Most that can be saved |",
		"|---|---|---|---|---|---|",
	}
	for _, function := range rows {
		name, way, reached, less := "`"+function+"`", "none without a loss", "", "0%"
		if function == "sed" {
			name = "`sed`, `head`, `tail`"
		}
		if by, ok := ways[function]; ok {
			way, reached, less = "`"+by.way+"`", each(is.reached[function]), fmt.Sprintf("%.2f%%", is.less[function])
		}
		out = append(out, fmt.Sprintf("| %s | %s | %.1f%% | %s | %s | %s |", name, each(is.calls[function]), is.share[function], way, reached, less))
	}
	return strings.Join(append(out, fmt.Sprintf("| **All together** | | | | | **%.1f%%** |", is.most)), "\n")
}

func ceilingsTable(t *testing.T) string {
	t.Helper()
	names, all := counts(t)
	out := []string{"| Recording | Jobs | Sessions | Everything the agent read | Most that all ways can save |", "|---|---|---|---|---|"}
	for _, name := range names {
		if kinds[name] == "" {
			t.Errorf("nobody says what the jobs of %s are", name)
		}
		is := all[name]
		out = append(out, fmt.Sprintf("| `%s` | %s | %d | %.0f%% (%.0f%%) of the price | %.1f%% (%.1f%%) |", name, kinds[name], is.sessions, 100*is.read/is.price, 100*is.read/is.gift, is.most, is.mostWithGift))
	}
	return strings.Join(out, "\n")
}

func ofUsualJobs(says func(found) string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		_, all := counts(t)
		return says(all[usualJobs])
	}
}

func needed(t *testing.T) string {
	t.Helper()
	_, all := counts(t)
	cost := paired(t, usualJobs, "does-nothing", "no-tool", "cost in dollars")
	shown := math.Round(10*all[usualJobs].most) / 10
	return fmt.Sprint(int(math.Ceil(float64(cost.Independent) * math.Pow(*cost.VisiblePct/shown, 2))))
}

func TestTheCountOfTheCommandsIsOfThePublishedSessions(t *testing.T) {
	var stored []ceiling.Recording
	load(t, ceiling.File, &stored)
	for _, one := range stored {
		var rec session.Recording
		load(t, "cases/"+one.Case+"/recording.json", &rec)
		want, got := map[string][2]float64{}, map[string][2]float64{}
		for _, row := range rec.Comparable() {
			if row.Arm == one.Side {
				want[row.StreamSHA256] = [2]float64{*row.AloneUSD, *row.CostUSD}
			}
		}
		for _, s := range one.Sessions {
			got[s.Stream] = [2]float64{s.PriceUSD, s.GiftUSD}
			if s.ReadUSD > s.GiftUSD {
				t.Errorf("%s: the outputs cost more than the whole session %s", one.Case, s.Stream)
			}
			if s.GiftUSD >= s.PriceUSD {
				t.Errorf("%s: the session %s got no gift, and the page about the price says that all got one", one.Case, s.Stream)
			}
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s has other sessions or other prices now: go run ./cmd/ceiling %s %s <folder of the recording>", one.Case, one.Case, one.Side)
		}
	}
}

func TestASentenceOfACaseIsTheRecordedOne(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(root(t), "cases", "*", "recording.json"))
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, path := range paths {
		dir := filepath.Dir(path)
		c, err := manifest.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		var rec session.Recording
		load(t, "cases/"+filepath.Base(dir)+"/recording.json", &rec)
		for _, arm := range c.Arms {
			if arm.Sentence == "" {
				continue
			}
			found++
			commands, _ := rec.Commands.Get(arm.Name)
			want := session.ArmCommands{Install: "mkdir -p ~/.claude && echo '" + arm.Sentence + "' >~/.claude/CLAUDE.md"}
			if !reflect.DeepEqual(commands, want) {
				t.Errorf("%s, %s: the recording ran %+v and the case names %q", c.ID, arm.Name, commands, arm.Sentence)
			}
		}
	}
	if found == 0 {
		t.Error("no case has a sentence")
	}
}

func TestTheTwoAddOnsOfTheUsualJobsHaveALineEach(t *testing.T) {
	var best result.Best
	load(t, "results/best.json", &best)
	for tool, asks := range map[string]string{
		"caveman":  "Answer in few words, and keep every technical fact.",
		"ponytail": "Make the smallest complete change, with a short and clear reply.",
	} {
		at := slices.IndexFunc(best.Choices, func(c result.Choice) bool { return c.Test == usualJobs && c.Tool == tool })
		if at < 0 || best.Choices[at].Asks != asks || best.Choices[at].CorrectedP == nil {
			t.Errorf("%s has no line, or it is no question", tool)
		}
	}
}

func TestTheFileOfWholeJobsIsThatOfTheProgram(t *testing.T) {
	names, all := counts(t)
	short := func(v float64) float64 { return math.Round(v*10) / 10 }
	var stored []ceiling.Recording
	load(t, ceiling.File, &stored)
	sideOf := map[string]string{}
	for _, one := range stored {
		sideOf[one.Case] = one.Side
	}
	list := []atMost{}
	for _, name := range names {
		is := all[name]
		alone, gift := partsOfThePrice(t, name, sideOf[name])
		one := atMost{
			Test: name, Usual: name == usualJobs, Jobs: strings.ReplaceAll(kinds[name], "`", ""), Sessions: is.sessions,
			shares: shares{short(100 * is.read / is.price), short(is.most), alone.parts.of(alone.paid, 1)},
			Gift:   shares{short(100 * is.read / is.gift), short(is.mostWithGift), gift.parts.of(gift.paid, 1)},
		}
		for _, function := range ceiling.Functions {
			if _, ok := ways[function]; !ok && is.share[function] > 0 {
				one.Without = append(one.Without, without{function, short(is.share[function])})
			}
		}
		slices.SortStableFunc(one.Without, func(a, b without) int { return compare(b.Pct, a.Pct, a.Command, b.Command) })
		one.Without = one.Without[:min(2, len(one.Without))]
		list = append(list, one)
	}
	raw, err := json.MarshalIndent(list, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	path := filepath.Join(root(t), wholeJobsFile)
	if *update {
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if stored, err := os.ReadFile(path); err != nil || !bytes.Equal(stored, raw) {
		t.Errorf("%s is out of date (%v); write it with: go test ./docs -run %s -update", wholeJobsFile, err, t.Name())
	}
}
