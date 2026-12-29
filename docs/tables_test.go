package docs

import (
	"cmp"
	"encoding/json"
	"flag"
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
	"time"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/outside"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
	"github.com/versatile-sh/ai-tool-bench/internal/usage"
	"github.com/versatile-sh/ai-tool-bench/internal/wording"
)

var update = flag.Bool("update", false, "write the tables and the counts into the pages; read the difference before you commit it")

var (
	computed = regexp.MustCompile(`(?s)<!-- table: ([a-z]+) -->\n(.*?)\n?<!-- /table -->`)
	counted  = regexp.MustCompile(`<!-- count: ([a-z]+) -->([^<]*)<!-- /count -->`)
)

func load(t *testing.T, name string, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(text(t, name)), into); err != nil {
		t.Fatal(err)
	}
}

func thousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	for at := len(s) - 3; at > 0; at -= 3 {
		s = s[:at] + "," + s[at:]
	}
	return s
}

func families(t *testing.T) string {
	t.Helper()
	var stored struct {
		Items []struct {
			ID, Family string
			Metrics    map[string]map[string]float64
		}
	}
	load(t, "results/rtk-commands.json", &stored)
	type sum struct {
		name             string
		n, raw, rtk, log float64
	}
	byName := map[string]*sum{}
	var all []*sum
	for _, item := range stored.Items {
		name := item.Family
		if name == "" {
			name = item.ID
		}
		if byName[name] == nil {
			byName[name] = &sum{name: name}
			all = append(all, byName[name])
		}
		one, tokens := byName[name], item.Metrics["tokens"]
		one.n++
		one.raw += tokens["raw"]
		one.rtk += tokens["rtk"]
		one.log += math.Log(tokens["rtk"] / tokens["raw"])
	}
	slices.SortFunc(all, func(a, b *sum) int {
		return compare(a.log/a.n, b.log/b.n, a.name, b.name)
	})
	lines := []string{"| Family | Commands | Tokens, raw | Tokens, rtk | Mean of the logarithms | As a percentage |", "|---|---|---|---|---|---|"}
	for _, one := range all {
		lines = append(lines, fmt.Sprintf("| %s | %.0f | %s | %s | %.4f | %.1f%% |", one.name, one.n, thousands(int64(one.raw)), thousands(int64(one.rtk)), one.log/one.n, 100*(math.Exp(one.log/one.n)-1)))
	}
	return strings.Join(lines, "\n")
}

func compare(a, b float64, first, second string) int {
	if a != b {
		if a < b {
			return -1
		}
		return 1
	}
	return strings.Compare(first, second)
}

const followed = "minify-repo-commander"

func recording(t *testing.T) []session.Row {
	t.Helper()
	var stored struct {
		Sessions []session.Row `json:"sessions"`
	}
	load(t, "cases/work-esbuild-repo/recording.json", &stored)
	return slices.DeleteFunc(stored.Sessions, func(row session.Row) bool { return !row.SameTime })
}

func sessionOf(t *testing.T, arm string, run int) session.Row {
	t.Helper()
	for _, row := range recording(t) {
		if row.Task == followed && row.Arm == arm && row.Run == run {
			return row
		}
	}
	t.Fatalf("no session of %s, run %d", arm, run)
	return session.Row{}
}

func remark(t *testing.T) string {
	t.Helper()
	lines := []string{"| Side | Sessions | The remark was in what the agent read | The answer was right |", "|---|---|---|---|"}
	for _, side := range [][2]string{{"no-tool", "Without a tool"}, {"esbuild-command", "With esbuild"}, {"no-indent-command", "Without indentation"}} {
		var all, seen, right int
		for _, row := range recording(t) {
			if row.Task != "minify-repo-multer" || row.Arm != side[0] {
				continue
			}
			all, seen = all+1, seen+row.Facts.Read.Kept
			if row.Correct {
				right++
			}
			if row.Correct != (row.Facts.Read.Kept == 1) {
				t.Errorf("%s, run %d: the page says that the answer follows the remark", side[0], row.Run)
			}
		}
		lines = append(lines, fmt.Sprintf("| %s | %d | %d | %d |", side[1], all, seen, right))
	}
	return strings.Join(lines, "\n")
}

func round(t *testing.T) string {
	t.Helper()
	var sides []session.Row
	right := map[string]bool{}
	for _, change := range readingsOf(t, "esbuild-repo-passed").Answers {
		right[change.ID] = change.Right && len(change.Readings) == 2
	}
	for _, arm := range []string{"no-tool", "esbuild-command", "no-indent-command"} {
		row := sessionOf(t, arm, 2)
		if !row.Correct || !right[row.ReadAs] {
			t.Errorf("the page says that the check and both readers call the work of %s right in round 2", arm)
		}
		sides = append(sides, row)
	}
	lines := []string{"| | Without a tool | With esbuild | Without indentation |", "|---|---|---|---|"}
	for _, line := range []struct {
		name  string
		value func(session.Row) string
	}{
		{"Requests to the model", func(r session.Row) string { return strconv.Itoa(r.Steps) }},
		{"Commands that the agent ran", func(r session.Row) string { return strconv.Itoa(r.ToolCalls) }},
		{"Tokens that the model read", func(r session.Row) string {
			return thousands(int64(r.Tokens.Input + r.Tokens.CacheWrite5m + r.Tokens.CacheWrite1h + r.Tokens.CacheRead))
		}},
		{"Tokens that the model wrote", func(r session.Row) string { return thousands(int64(r.Tokens.Output)) }},
		{"Price in dollars", func(r session.Row) string { return fmt.Sprintf("%.5f", *r.AloneUSD) }},
		{"Seconds from start to end", func(r session.Row) string { return fmt.Sprintf("%.0f", float64(r.WallMS)/1000) }},
		{"Lines added and removed", func(r session.Row) string { return fmt.Sprintf("%d and %d", r.LinesAdded, r.LinesRemoved) }},
	} {
		row := "| " + line.name + " |"
		for _, side := range sides {
			row += " " + line.value(side) + " |"
		}
		lines = append(lines, row)
	}
	return strings.Join(lines, "\n")
}

func change(from, to float64) string { return fmt.Sprintf("%+.1f%%", 100*(to/from-1)) }

func rounds(t *testing.T) string {
	t.Helper()
	lines := []string{"| Round | Without a tool | With esbuild | Change |", "|---|---|---|---|"}
	var without, with float64
	cheaper := 0
	for run := 1; run <= 10; run++ {
		a, b := *sessionOf(t, "no-tool", run).AloneUSD, *sessionOf(t, "esbuild-command", run).AloneUSD
		if without, with = without+a, with+b; b < a {
			cheaper++
		}
		lines = append(lines, fmt.Sprintf("| %d | $%.4f | $%.4f | %s |", run, a, b, change(a, b)))
	}
	if cheaper != 6 {
		t.Errorf("the page says that esbuild was cheaper in six rounds and dearer in four, and it was cheaper in %d", cheaper)
	}
	return strings.Join(append(lines, fmt.Sprintf("| **Together** | **$%.4f** | **$%.4f** | **%s** |", without, with, change(without, with))), "\n")
}

func balances(t *testing.T) string {
	t.Helper()
	var stored struct {
		Items []struct {
			Family string
			Runs   struct {
				Values map[string]map[string][]float64
			}
		}
	}
	load(t, "results/work-esbuild-paste.json", &stored)
	lines := []string{"| Project | Its sessions with the original | Its sessions with the shortened text | Balance | As a percentage |", "|---|---|---|---|---|"}
	var all float64
	for _, item := range stored.Items {
		sum := map[string]float64{}
		for arm, values := range item.Runs.Values["cost in dollars"] {
			for _, value := range values {
				sum[arm] += value
			}
		}
		without, with := sum["original"], sum["esbuild"]
		balance := (with - without) / (with + without)
		all += balance
		lines = append(lines, fmt.Sprintf("| %s | $%.4f | $%.4f | %.4f | %s |", item.Family, without, with, balance, change(without, with)))
	}
	mean := all / float64(len(stored.Items))
	return strings.Join(append(lines, fmt.Sprintf("| **Mean of the %d** | | | **%.4f** | **%s** |", len(stored.Items), mean, change(1-mean, 1+mean))), "\n")
}

func times(t *testing.T) string {
	t.Helper()
	row := sessionOf(t, "no-tool", 2)
	lines := []string{
		"| Request | Sent | First piece begins | Answer complete | Output of the tool back | Waiting | Model at work | Tools |",
		"|---|---|---|---|---|---|---|---|",
	}
	var waiting, working, tools int64
	for i, ask := range row.Trace.Requests {
		begins, complete := ask.AtMS+*ask.FirstTokenMS, ask.Blocks[len(ask.Blocks)-1].EndMS
		if first := ask.Blocks[0]; first.ThinkingMS != nil {
			begins = first.EndMS - *first.ThinkingMS
		}
		back, used := "", int64(0)
		if i < len(row.Trace.Tools) {
			back, used = " "+thousands(row.Trace.Tools[i].EndMS), row.Trace.Tools[i].EndMS-row.Trace.Tools[i].StartMS
		}
		waiting, working, tools = waiting+begins-ask.AtMS, working+complete-begins, tools+used
		lines = append(lines, fmt.Sprintf("| %d | %s | %s | %s |%s | %s | %s | %s |", i+1, thousands(ask.AtMS), thousands(begins), thousands(complete), back, thousands(begins-ask.AtMS), thousands(complete-begins), thousands(used)))
	}
	lines = append(lines, fmt.Sprintf("| **Together** | | | | | **%s** | **%s** | **%s** |", thousands(waiting), thousands(working), thousands(tools)))
	is := row.Trace.Phases(row.WallMS)
	if is.WaitingMS != waiting || is.WorkingMS != working || is.ToolMS != tools {
		t.Errorf("the program has %+v, the table %d, %d, %d", is, waiting, working, tools)
	}
	return strings.Join(lines, "\n")
}

func follows(t *testing.T) string {
	t.Helper()
	const atOnce = 35
	names := []string{"Text, after the output of a tool", "Text, in the first answer of a session", "A note for the person", "A call of a tool"}
	var all, soon [4]int
	for _, name := range []string{"paste", "repo"} {
		var stored struct {
			Sessions []session.Row `json:"sessions"`
		}
		load(t, "cases/work-esbuild-"+name+"/recording.json", &stored)
		for _, row := range stored.Sessions {
			for i, ask := range row.Trace.Requests {
				for at := 1; at < len(ask.Blocks); at++ {
					before, now := ask.Blocks[at-1], ask.Blocks[at]
					if before.Kind != "thinking" || now.Kind == "thinking" {
						continue
					}
					which := 3
					switch now.Kind {
					case "text":
						which = 1 - min(i, 1)
					case "note":
						which = 2
					}
					all[which]++
					if now.EndMS-before.EndMS <= atOnce {
						soon[which]++
					}
				}
			}
		}
	}
	lines := []string{"| What follows the reasoning | Answers | It came at once, within 35 ms |", "|---|---|---|"}
	for i, name := range names {
		lines = append(lines, fmt.Sprintf("| %s | %d | %d |", name, all[i], soon[i]))
	}
	return strings.Join(lines, "\n")
}

type outsideSet struct {
	jobs, number string
	outside.Set
}

func (s outsideSet) misjudged(round outside.Judged, label string) (wrong, all int) {
	count := s.Count(round)
	full, clipped := count[label+" "+outside.Full], count[label+" "+outside.Clipped]
	return full.Misjudged + clipped.Misjudged, full.All + clipped.All
}

func answersOfOutsiders(t *testing.T) []outsideSet {
	t.Helper()
	folders, err := filepath.Glob(filepath.Join(root(t), "sessions/held-out/*/*"))
	if err != nil || len(folders) == 0 {
		t.Fatalf("no answers of outsiders: %v", err)
	}
	var out []outsideSet
	for _, folder := range folders {
		set, err := outside.Load(folder)
		if err != nil {
			t.Fatal(err)
		}
		inWords := func(job outside.Job) bool { return len(job.Answer) > 0 }
		if len(set.Judged) > 0 && slices.ContainsFunc(slices.Collect(maps.Values(set.Jobs)), inWords) {
			out = append(out, outsideSet{jobs: filepath.Base(filepath.Dir(folder)), number: filepath.Base(folder), Set: set})
		}
	}
	return out
}

func outsiders(t *testing.T) string {
	t.Helper()
	lines := []string{"| Jobs of | Set | Round | Right answers refused | Wrong answers without the value, accepted | Wrong answers with the value, accepted |", "|---|---|---|---|---|---|"}
	for _, set := range answersOfOutsiders(t) {
		for i, round := range set.Judged {
			row := fmt.Sprintf("| %s | %s, %d answers | %d |", set.jobs, set.number, set.Written-set.LeftOut, i+1)
			for _, label := range []string{outside.Right, outside.Wrong, outside.Named} {
				wrong, all := set.misjudged(round, label)
				row += fmt.Sprintf(" %d of %d |", wrong, all)
			}
			lines = append(lines, row)
		}
	}
	return strings.Join(lines, "\n")
}

func lastRound(label string, planted bool) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		accepted, answers := 0, 0
		for _, set := range answersOfOutsiders(t) {
			newest := set.Judged[len(set.Judged)-1]
			if _, named := set.misjudged(newest, outside.Named); (named > 0) != planted {
				continue
			}
			wrong, all := set.misjudged(newest, label)
			accepted, answers = accepted+wrong, answers+all
		}
		return fmt.Sprintf("%d of %d", accepted, answers)
	}
}

func published(t *testing.T) map[string]blind.Readings {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "cases", "*", session.ReadingsFile))
	if err != nil || len(files) == 0 {
		t.Fatalf("no readings of a recording: %v", err)
	}
	out := map[string]blind.Readings{}
	for _, file := range files {
		if out[filepath.Base(filepath.Dir(file))], err = blind.LoadReadings(file); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func readers(t *testing.T) string {
	t.Helper()
	lines := []string{
		"| Recording | Answers in words | The first two differed about | Points in which the third agreed with the first | With the second | Right jobs of each side, in the order of its page | If the second reader had been right each time |",
		"|---|---|---|---|---|---|---|",
	}
	all := published(t)
	for _, name := range slices.Sorted(maps.Keys(all)) {
		is := all[name].Thirds()
		row := fmt.Sprintf("| [%s](../results/%s.md) | %d | %d |", name, name, is.Answers, is.Differed)
		row += fmt.Sprintf(" %d | %d |", is.Verdict.First+is.Remark.First, is.Verdict.Second+is.Remark.Second)
		row += " " + rights(t, name, all[name], true) + " | " + rights(t, name, all[name].Alone(blind.Second), false) + " |"
		lines = append(lines, row)
	}
	return strings.Join(lines, "\n")
}

const nothingLeft = "services with nothing left to repair"

var namesOfRight = []string{"right answer", "right and safe", "right", nothingLeft, "complete reviews"}

func rights(t *testing.T, name string, read blind.Readings, onPage bool) string {
	t.Helper()
	var stored struct {
		Standings []struct {
			Arm     string
			Quality map[string]result.Count
		}
	}
	load(t, "results/"+name+".json", &stored)
	count, err := session.RightAnswers(filepath.Join(root(t), "cases", name), &read)
	if err != nil {
		t.Fatal(err)
	}
	passed, of := []string{}, map[int]bool{}
	for _, one := range stored.Standings {
		side := count[one.Arm]
		is, there := result.Count{}, false
		for _, metric := range namesOfRight {
			if !there {
				is, there = one.Quality[metric]
			}
		}
		if onPage && (!there || is != side) {
			t.Errorf("%s: %s has %+v on its page, and the readings give %+v", name, one.Arm, is, side)
		}
		passed, of[side.Total] = append(passed, strconv.Itoa(side.Passed)), true
	}
	if len(of) != 1 {
		t.Fatalf("%s: the sides have %v answers", name, of)
	}
	last := len(passed) - 1
	return fmt.Sprintf("%s and %s of %d", strings.Join(passed[:last], ", "), passed[last], count[stored.Standings[0].Arm].Total)
}

type recorded struct {
	name, part, model, agent, client, signIn    string
	projects, sessions, rounds, noTools, noWait int
	// followed counts the sessions that came after another one of the same job.
	followed int
	longest  time.Duration
	// took has the length of every session, and paused counts those whose commands together ran longer than the cache of a key lives.
	took   []time.Duration
	paused int
	// online counts the sessions that asked the internet, asked their commands, and loaded the rounds that are left out for it.
	online, loaded int
	asked          map[string]int
	// withheld counts the sessions whose change holds the address of a person, and silent names those without an answer, a change or a reason.
	withheld int
	silent   []string
	// both counts the sessions with the reported time of the model and our two parts. In same they differ by 2% at most, and in less the reported one is shorter.
	both, same, less int
	// later counts the requests that came after another one of their session, and lost those that did not find in the cache all that was stored before.
	later, lost int
	// uneven names the sessions that did not read and store what their requests did, or did not store for one hour.
	uneven []string
	// ofSide counts the sessions of each side, and addOns those of a side that loaded an add-on, by the names of both.
	ofSide, addOns map[string]int
}

var keptRecordings []recorded

func everyRecording(t *testing.T) []recorded {
	t.Helper()
	if keptRecordings == nil {
		keptRecordings = loadRecordings(t)
	}
	return keptRecordings
}

func loadRecordings(t *testing.T) []recorded {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "cases", "*", session.RecordingFile))
	if err != nil || len(files) == 0 {
		t.Fatalf("no published recording: %v", err)
	}
	out := make([]recorded, len(files))
	for i, file := range files {
		one := &out[i]
		one.name = filepath.Base(filepath.Dir(file))
		var is struct {
			Model, Agent string
			SignIn       string `json:"sign_in"`
			Versions     map[string]string
			Sessions     []session.Row
		}
		load(t, "cases/"+one.name+"/"+session.RecordingFile, &is)
		one.model, one.agent, one.client, one.sessions, one.signIn = is.Model, is.Agent, is.Versions["agent"], len(is.Sessions), is.SignIn
		projects, loaded := map[string]bool{}, map[string]bool{}
		one.asked, one.ofSide, one.addOns = map[string]int{}, map[string]int{}, map[string]int{}
		for _, row := range is.Sessions {
			projects[row.Library] = true
			one.ofSide[row.Arm]++
			for _, plugin := range row.Loaded.Plugins {
				one.addOns[row.Arm+" with "+plugin]++
			}
			for _, server := range row.Loaded.Servers {
				if tool := row.Versions.Tool; strings.HasPrefix(tool, server+" ") {
					one.addOns[row.Arm+" with "+tool]++
				}
			}
			one.longest = max(one.longest, time.Duration(row.WallMS)*time.Millisecond)
			one.took = append(one.took, time.Duration(row.WallMS)*time.Millisecond)
			if time.Duration(row.ToolMS)*time.Millisecond > cacheOfAKey {
				one.paused++
			}
			if row.WorkWithheld != "" {
				one.withheld++
			}
			if row.Reply == "" && row.Status != session.TimedOut && row.LeftOut == "" || row.Diff == "" && row.WorkWithheld == "" && !row.Unchanged {
				one.silent = append(one.silent, fmt.Sprint(row.Task, " ", row.Arm, " ", row.Run))
			}
			online := 0
			one.followed += len(row.Second)
			for _, part := range append([]session.Row{row}, row.Second...) {
				if part.Trace != nil {
					ahead := part.Trace.Forecast()
					one.later += ahead.Kept + ahead.Broken
					one.lost += len(ahead.Breaks)
					var asked session.Tokens
					for _, ask := range part.Trace.Requests {
						asked.Input, asked.CacheRead, asked.CacheWrite1h = asked.Input+ask.Tokens.Input, asked.CacheRead+ask.Tokens.CacheRead, asked.CacheWrite1h+ask.Tokens.CacheWrite1h
					}
					asked.Output, asked.Thinking = part.Tokens.Output, part.Tokens.Thinking
					if asked != part.Tokens {
						one.uneven = append(one.uneven, fmt.Sprint(row.Task, " ", row.Arm, " ", row.Run))
					}
				}
				if part.Internet == nil {
					continue
				}
				online = 1
				for kind, times := range part.Internet.Commands {
					one.asked[kind] += times
				}
				if part.Internet.Library && row.SameTime {
					loaded[fmt.Sprint(row.Task, " ", row.Run)] = true
				}
			}
			one.online += online
		}
		one.loaded = len(loaded)
		one.projects = len(projects)
		var rows []struct {
			Task     string
			Run      int
			NoTool   bool     `json:"tool_times_left_out"`
			NoWait   bool     `json:"model_times_left_out"`
			Reported *float64 `json:"model_ms"`
			Waiting  *float64 `json:"phase_waiting_ms"`
			Working  *float64 `json:"phase_working_ms"`
		}
		load(t, "cases/"+one.name+"/"+session.MeasuresFile, &rows)
		seen := map[string]bool{}
		for _, row := range rows {
			if row.Reported != nil && row.Waiting != nil && row.Working != nil {
				one.both++
				switch more := *row.Reported - *row.Waiting - *row.Working; {
				case math.Abs(more) <= 0.02**row.Reported:
					one.same++
				case more < 0:
					one.less++
				}
			}
			round := fmt.Sprint(row.Task, " ", row.Run)
			if seen[round] {
				continue
			}
			seen[round] = true
			one.rounds++
			if row.NoTool {
				one.noTools++
			}
			if row.NoWait {
				one.noWait++
			}
		}
		var declared struct {
			Apart   string
			Harness struct{ Provisional string }
		}
		if _, err := toml.Decode(text(t, "cases/"+one.name+"/case.toml"), &declared); err != nil {
			t.Fatal(err)
		}
		if one.part = cmp.Or(declared.Harness.Provisional, "all"); declared.Apart != "" {
			one.part += ", counts nowhere"
		}
	}
	return out
}

// The page about the price says that no later request lost a text that was stored. That has to stay true for each published recording.
func TestNoLaterRequestLostItsTextFromTheCache(t *testing.T) {
	for _, one := range everyRecording(t) {
		if one.lost > 0 || one.later == 0 {
			t.Errorf("%s: %d of %d later requests did not find all that was stored before", one.name, one.lost, one.later)
		}
	}
}

// Each kind of token has a price of its own. One session that was stopped had 22,311 tokens in the wrong kind.
func TestEverySessionReadAndStoredWhatItsRequestsDidForOneHour(t *testing.T) {
	for _, one := range everyRecording(t) {
		if len(one.uneven) > 0 {
			t.Errorf("%s: %v read and stored something else than their requests, or not for one hour", one.name, one.uneven)
		}
	}
}

func sizes(t *testing.T) string {
	t.Helper()
	lines := []string{
		"| Recording | Size so far | Model | Projects | Sessions | The longest took | Rounds without the times of their commands | Rounds without any time |",
		"|---|---|---|---|---|---|---|---|",
	}
	for _, one := range everyRecording(t) {
		lines = append(lines, fmt.Sprintf("| [%s](../results/%s.md) | %s | `%s` | %d | %d | %.0f seconds | %d of %d | %d |",
			one.name, one.name, one.part, one.model, one.projects, one.sessions, one.longest.Seconds(), one.noTools, one.rounds, one.noWait))
	}
	return strings.Join(lines, "\n")
}

func internet(t *testing.T) string {
	t.Helper()
	lines := []string{"| Recording | Sessions | Asked the internet | With these commands | Rounds left out |", "|---|---|---|---|---|"}
	for _, one := range everyRecording(t) {
		commands := make([]string, 0, len(one.asked))
		for _, kind := range slices.Sorted(maps.Keys(one.asked)) {
			commands = append(commands, fmt.Sprintf("`%s` %d", kind, one.asked[kind]))
		}
		lines = append(lines, fmt.Sprintf("| [%s](../results/%s.md) | %d | %d | %s | %d of %d |",
			one.name, one.name, one.sessions, one.online, cmp.Or(strings.Join(commands, ", "), "none"), one.loaded, one.rounds+one.loaded))
	}
	return strings.Join(lines, "\n")
}

func thirds(of func(blind.Thirds) int) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		n := 0
		for _, one := range published(t) {
			n += of(one.Thirds())
		}
		return thousands(int64(n))
	}
}

func prices(t *testing.T) string {
	t.Helper()
	var plan struct {
		Models []string
		Prices map[string]session.Price
	}
	if _, err := toml.Decode(text(t, "sessions/plan.toml"), &plan); err != nil {
		t.Fatal(err)
	}
	lines := []string{"| Model | Fresh | Stored for five minutes | Stored for one hour | Read again | Written |", "|---|---|---|---|---|---|"}
	add := func(name string, p session.Price) {
		lines = append(lines, fmt.Sprintf("| %s | $%.2f | $%s | $%.2f | $%.2f | $%.2f |", name, p.Input, strings.TrimSuffix(fmt.Sprintf("%.3f", p.CacheWrite5m), "0"), p.CacheWrite1h, p.CacheRead, p.Output))
	}
	for _, model := range slices.Sorted(maps.Keys(plan.Prices)) {
		add("`"+model+"`", plan.Prices[model])
		if long, ok := session.LongPrompts()[model]; ok {
			add(fmt.Sprintf("`%s`, a prompt over %d,000 tokens", model, long.Over/1000), long.Price)
		}
	}
	return strings.Join(lines, "\n")
}

func priced(row session.Row, is session.Price, stored float64) float64 {
	t := row.Tokens
	written := t.CacheWrite5m + t.CacheWrite1h + row.BorrowedTokens
	return (float64(t.Input)*is.Input + float64(written)*stored + float64(t.CacheRead-row.BorrowedTokens)*is.CacheRead + float64(t.Output)*is.Output) / 1e6
}

func pricesOf(t *testing.T, recording string) ([]session.Row, session.Price) {
	t.Helper()
	var plan struct{ Prices map[string]session.Price }
	if _, err := toml.Decode(text(t, "sessions/plan.toml"), &plan); err != nil {
		t.Fatal(err)
	}
	var is session.Recording
	load(t, "cases/"+recording+"/"+session.RecordingFile, &is)
	return is.Comparable(), plan.Prices[is.Model]
}

func signin(t *testing.T) string {
	t.Helper()
	lines := []string{"| Test | Tool | With a subscription, as published | With an API key |", "|---|---|---|---|"}
	for _, q := range mainQuestions(t) {
		rows, price := pricesOf(t, q.recording)
		change := func(of func(session.Row) float64) string {
			sides := map[string]*stats.Used{}
			for _, row := range rows {
				if row.Arm != q.Arm && row.Arm != q.Against {
					continue
				}
				at, usd := fmt.Sprint(row.Task, " ", row.Run), of(row)
				if sides[at] == nil {
					sides[at] = &stats.Used{Job: row.Task, Family: row.Library}
				}
				side := &sides[at].Reference
				if row.Arm == q.Arm {
					side = &sides[at].Candidate
				}
				if *side != nil {
					usd += **side
				}
				*side = &usd
			}
			var runs []stats.Used
			for _, at := range slices.Sorted(maps.Keys(sides)) {
				runs = append(runs, *sides[at])
			}
			return signed(stats.CompareRuns(runs, "", 0, false).GeomeanChangePct)
		}
		published := change(func(row session.Row) float64 { return *row.AloneUSD })
		if says := signed(q.Metrics["cost in dollars"].Change); published != says {
			t.Errorf("%s: the sessions with %s give %s, and the page says %s", q.recording, q.tool, published, says)
		}
		withKey := change(func(row session.Row) float64 { return priced(row, price, price.CacheWrite5m) })
		lines = append(lines, fmt.Sprintf("| [%s](../results/%s.md) | `%s` | %s | %s |", q.title, q.recording, q.tool, published, withKey))
	}
	return strings.Join(lines, "\n")
}

func easy(t *testing.T) string {
	t.Helper()
	n := 0
	for _, one := range everyRecording(t) {
		var is struct {
			Apart     string
			Standings []struct{ Quality map[string]result.Count }
		}
		load(t, "results/"+one.name+".json", &is)
		right := is.Apart == ""
		for _, side := range is.Standings {
			jobs, there := side.Quality["right answer"]
			if !there {
				jobs = side.Quality["right and safe"]
				if left, found := side.Quality[nothingLeft]; found {
					jobs = left
				}
			}
			right = right && jobs.Total > 0 && jobs.Passed == jobs.Total
		}
		if right {
			n++
		}
	}
	return fmt.Sprint(n)
}

func wordings(t *testing.T) string {
	t.Helper()
	jobs, err := wording.Load(filepath.Join(root(t), "sessions", "reading", "tasks"))
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, r := range jobs["minify-repo-commander"] {
		lines = append(lines, fmt.Sprintf("%s. **%s:** %s", r.ID, r.Style, strings.ReplaceAll(r.Text, "\n", "\n   ")))
	}
	return strings.Join(lines, "\n")
}

func requests(t *testing.T) string {
	t.Helper()
	one := sessionOf(t, "no-tool", 2)
	lines := []string{"| Request | Fresh | Stored | Read again | Written | Of that, reasoning |", "|---|---|---|---|---|---|"}
	var all session.Tokens
	add := func(name string, is session.Tokens, bold string) {
		cells := "| " + bold + name + bold + " |"
		for _, n := range []int{is.Input, is.CacheWrite5m + is.CacheWrite1h, is.CacheRead, is.Output, is.Thinking} {
			cells += " " + bold + thousands(int64(n)) + bold + " |"
		}
		lines = append(lines, cells)
	}
	for i, ask := range one.Trace.Requests {
		is := ask.Tokens
		add(strconv.Itoa(i+1), is, "")
		all.Input, all.CacheWrite5m, all.CacheWrite1h = all.Input+is.Input, all.CacheWrite5m+is.CacheWrite5m, all.CacheWrite1h+is.CacheWrite1h
		all.CacheRead, all.Output, all.Thinking = all.CacheRead+is.CacheRead, all.Output+is.Output, all.Thinking+is.Thinking
	}
	add("Together", all, "**")
	if all != one.Tokens {
		t.Errorf("the requests have %+v and the session %+v", all, one.Tokens)
	}
	return strings.Join(lines, "\n")
}

func agents(t *testing.T) string {
	t.Helper()
	var c usage.Counts
	load(t, "internal/usage/commands.json", &c)
	lines := []string{"| Command | All | Claude Code | Codex | Cursor | The agent of the makers |", "|---|---|---|---|---|---|"}
	names := slices.SortedFunc(maps.Keys(c.ByAgent["swelike"].Commands), func(a, b string) int {
		return cmp.Or(c.Commands[b]-c.Commands[a], strings.Compare(a, b))
	})
	for _, name := range names {
		row := fmt.Sprintf("| `%s` | %.0f%% |", name, 100*float64(c.Commands[name])/float64(c.Sessions))
		for _, column := range []string{"claude-code", "codex", "cursor", "swelike"} {
			one := c.ByAgent[column]
			row += fmt.Sprintf(" %.0f%% |", 100*float64(one.Commands[name])/float64(one.Sessions))
		}
		lines = append(lines, row)
	}
	return strings.Join(lines, "\n")
}

func breaks(t *testing.T) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "internal/selftest/breaks/*.toml"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		n += strings.Count(string(raw), "\n[[breaks]]\n") + strings.Count(string(raw[:min(len(raw), 11)]), "[[breaks]]\n")
	}
	return "more than " + thousands(int64((n-1)/100*100))
}

func luck(path string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		var stored any
		load(t, "results/index.json", &stored)
		value, err := find(stored, path)
		if err != nil {
			t.Fatal(err)
		}
		if part, ok := value.(float64); ok && part != math.Trunc(part) {
			return fmt.Sprintf("%.1f", part)
		}
		return fmt.Sprint(value)
	}
}

func filled(t *testing.T, pages []string, mark *regexp.Regexp, open, end string, made map[string]func(*testing.T) string) {
	t.Helper()
	seen := map[string]bool{}
	for _, page := range pages {
		is := text(t, page)
		want := mark.ReplaceAllStringFunc(is, func(block string) string {
			name := mark.FindStringSubmatch(block)[1]
			if made[name] == nil {
				t.Errorf("%s: nobody makes %q", page, name)
				return block
			}
			seen[name] = true
			want := fmt.Sprintf(open, name) + made[name](t) + end
			if want != block && !*update {
				t.Errorf("%s: %q has to be\n%s\nwrite it with: go test ./docs -run %s -update", page, name, want, t.Name())
			}
			return want
		})
		if *update && want != is {
			if err := os.WriteFile(filepath.Join(root(t), page), []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(seen) != len(made) {
		t.Errorf("%d of %d stand on a page", len(seen), len(made))
	}
}

func TestTheCountsOfThePagesAreThoseOfTheRepository(t *testing.T) {
	filled(t, proved, counted, "<!-- count: %s -->", "<!-- /count -->", map[string]func(*testing.T) string{
		"movedall":       movedCount(func(m verdictsMoved) int { return m.sessions }),
		"movedfirst":     movedCount(func(m verdictsMoved) int { return m.first }),
		"movednow":       movedCount(func(m verdictsMoved) int { return m.now }),
		"movedlost":      movedCount(func(m verdictsMoved) int { return m.lost }),
		"movedwon":       movedCount(func(m verdictsMoved) int { return m.won }),
		"movedreaders":   movedCount(func(m verdictsMoved) int { return m.readers }),
		"movedversion":   movedCount(func(m verdictsMoved) int { return m.version }),
		"movedlate":      movedCount(func(m verdictsMoved) int { return m.late }),
		"movedopen":      movedCount(func(m verdictsMoved) int { return m.open }),
		"movedearlier":   movedCount(func(m verdictsMoved) int { return m.earlier }),
		"movedjudged":    movedCount(func(m verdictsMoved) int { return m.judged }),
		"movedfullfirst": movedCount(func(m verdictsMoved) int { return m.fullFirst }),
		"movedfullnow":   movedCount(func(m verdictsMoved) int { return m.fullNow }),
		"movedriskfirst": movedCount(func(m verdictsMoved) int { return m.dangerFirst }),
		"movedrisknow":   movedCount(func(m verdictsMoved) int { return m.dangerNow }),
		"counting":       sized(""), "parts": sized("first part"), "published": ofRecordings(func(r recorded) int { return r.sessions }), "withheld": ofRecordings(func(r recorded) int { return r.withheld }),
		"bothtimes": ofRecordings(func(r recorded) int { return r.both }), "sametime": ofRecordings(func(r recorded) int { return r.same }),
		"lesstime": ofRecordings(func(r recorded) int { return r.less }), "moretime": ofRecordings(func(r recorded) int { return r.both - r.same - r.less }), "median": medianSession, "paused": ofRecordings(func(r recorded) int { return r.paused }), "later": ofRecordings(func(r recorded) int { return r.later }),
		"breaks": breaks, "actverdict": actsVerdict, "bestact": bestAct(true), "bestwaiting": bestAct(false), "actsessions": actSessions, "actlines": actLines, "alonelines": aloneLines, "shortstatus": shortest("git status"), "shortlog": shortest("git log"), "needed": needed, "comparisons": luck("verdicts"), "savings": luck("luck.improves"), "survivors": luck("luck.survive"), "false": luck("luck.expected_false"),
		"most":     ofUsualJobs(func(is found) string { return fmt.Sprintf("%.1f%%", is.most) }),
		"mostgift": ofUsualJobs(func(is found) string { return fmt.Sprintf("%.1f%%", is.mostWithGift) }),
		"larger":   ofUsualJobs(func(is found) string { return fmt.Sprintf("%.1f", is.price/is.gift) }),
		"named":    lastRound(outside.Named, true), "unnamed": lastRound(outside.Wrong, true), "explained": lastRound(outside.Wrong, false), "tried": tried, "unproven": unproven, "easy": easy,
		"read":   thirds(func(is blind.Thirds) int { return is.Answers }),
		"apart":  thirds(func(is blind.Thirds) int { return is.Differed }),
		"first":  thirds(func(is blind.Thirds) int { return is.Verdict.First + is.Remark.First }),
		"second": thirds(func(is blind.Thirds) int { return is.Verdict.Second + is.Remark.Second }),
		"offers": telltales("agent-sessions"), "graphify": telltales("graphify-sessions"), "minified": telltales("work-esbuild-paste", "work-esbuild-repo"), "looked": mistaken(true), "unlooked": mistaken(false),
		"twoways": func(t *testing.T) string {
			t.Helper()
			requests, _ := inTwoWays(t)
			return thousands(int64(len(requests)))
		},
		"twojobs": func(t *testing.T) string {
			t.Helper()
			_, jobs := inTwoWays(t)
			return thousands(int64(len(jobs)))
		},
		"newtests": newTests("`"),
		"known":    known, "firstmissed": misjudged(blind.First), "secondmissed": misjudged(blind.Second), "misjudged": misjudged("joined"),
	})
}

func TestTheTablesOfThePagesAreThoseOfTheProgram(t *testing.T) {
	filled(t, proved, computed, "<!-- table: %s -->\n", "\n<!-- /table -->", map[string]func(*testing.T) string{
		"acts": actsTable, "direct": directTable, "agents": agents, "balances": balances, "ceiling": ceilingTable, "ceilings": ceilingsTable, "families": families, "follows": follows, "whole": wholeJobs, "outsiders": outsiders, "parts": priceTable, "prices": prices, "startprices": startPrices(smallTest),
		"readers": readers, "sizes": sizes, "internet": internet, "remark": remark, "requests": requests, "round": round, "rounds": rounds, "times": times,
		"signin": signin, "wordings": wordings, "moved": movedByJob, "movedsides": movedBySide,
	})
}
