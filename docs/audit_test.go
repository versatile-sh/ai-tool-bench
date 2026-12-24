package docs

import (
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/outside"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
	"github.com/versatile-sh/ai-tool-bench/internal/wording"
)

const (
	audited = "docs/EVALS-AUDIT.md"
	decided = "sessions/readings/DECISIONS.md"
)

var ourJobs = []struct{ what, folder, begins, decides string }{
	{"Coding jobs: repair something", "sessions/tasks", "fix-", "hidden tests that run the code"},
	{"Coding jobs: build something", "sessions/tasks", "build-", "hidden tests that run the code"},
	{"Coding jobs: explain code", "sessions/tasks", "understand-", "readers"},
	{"esbuild: a pasted file", "sessions/reading/tasks", "minify-paste-", "readers"},
	{"esbuild: a whole project", "sessions/reading/tasks", "minify-repo-", "tests that run the code, or readers"},
	{"html-to-markdown: a page", "sessions/reading/tasks", "docs-", "readers"},
	{"TOON: a file with data", "sessions/reading/tasks", "data-", "readers"},
	{"ast-grep: the outline of a project", "sessions/reading/tasks", "outline-", "readers"},
	{"yek: a packed project", "sessions/reading/tasks", "pack-", "readers"},
	{"difftastic: a change", "sessions/reading/tasks", "diff-", "readers"},
	{"Graphify: how a project hangs together", "sessions/graphify", "", "readers"},
	{"comby and codemod: one change in many places", "sessions/rewrite/tasks", "", "a list of all places from the parser of the language, and tests; readers where the list does not know a text"},
	{"Three forms of a request, a test of its own", "sessions/wording/tasks", "", "hidden tests that run the code"},
}

func everyRequest(t *testing.T) (byFolder map[string]map[string][]wording.Request, all []wording.Text) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "sessions", "*", "tasks"))
	if err != nil {
		t.Fatal(err)
	}
	byFolder = map[string]map[string][]wording.Request{}
	for _, folder := range append(files, filepath.Join(root(t), "sessions", "tasks"), filepath.Join(root(t), "sessions", "graphify")) {
		jobs, err := wording.Load(folder)
		if err != nil {
			t.Fatal(err)
		}
		name, err := filepath.Rel(root(t), folder)
		if err != nil {
			t.Fatal(err)
		}
		byFolder[filepath.ToSlash(name)] = jobs
		for _, job := range jobs {
			for _, one := range job {
				all = append(all, wording.Read(one.Text))
			}
		}
	}
	return byFolder, all
}

func jobs(t *testing.T) string {
	t.Helper()
	byFolder, all := everyRequest(t)
	lines := []string{"| Jobs | Folder | Number | Requests | Who decides |", "|---|---|---|---|---|"}
	number, requests := 0, 0
	for _, group := range ourJobs {
		n, r := 0, 0
		for name, job := range byFolder[group.folder] {
			if strings.HasPrefix(name, group.begins) {
				n, r = n+1, r+len(job)
			}
		}
		number, requests = number+n, requests+r
		folder := fmt.Sprintf("[`%s`](../%s)", strings.TrimPrefix(group.folder+"/"+group.begins, "sessions/"), group.folder)
		lines = append(lines, fmt.Sprintf("| %s | %s | %d | %d | %s |", group.what, folder, n, r, group.decides))
	}
	if requests != len(all) {
		t.Errorf("%d of %d requests are in a group; a new folder of jobs needs a line in ourJobs", requests, len(all))
	}
	return strings.Join(append(lines, fmt.Sprintf("| Together | | %d | %d | |", number, requests)), "\n")
}

func habits(t *testing.T) string {
	t.Helper()
	_, all := everyRequest(t)
	ours, people := wording.Measure(all), wording.People
	short := func(s wording.Spread) string { return fmt.Sprintf("%d%%", int(math.Round(100*s.Sizes[wording.Short]))) }
	lines := []string{
		fmt.Sprintf("| | %s real requests | Our %d |", thousands(int64(people.Requests)), len(all)), "|---|---|---|",
		fmt.Sprintf("| Words in the middle request | %d | %d |", people.Words[50], ours.Words[50]),
		fmt.Sprintf("| Up to 20 words | %s | %s |", short(people), short(ours)),
	}
	for _, one := range [][2]string{
		{"On one line", "lines"}, {"Ends without a mark", "open"}, {"Starts with a small letter", "small"},
		{"Has a typing error", "typo"}, {"Says please or thanks", "please"}, {"States a rule", "rule"},
		{"Asks for tests", "tests"}, {"Asks a question", "question"}, {"Names a function or another piece of code", "name"},
	} {
		lines = append(lines, fmt.Sprintf("| %s | %.0f%% | %.0f%% |", one[0], 100*people.Shares[one[1]], 100*ours.Shares[one[1]]))
	}
	return strings.Join(lines, "\n")
}

func readings(t *testing.T) string {
	t.Helper()
	lines := []string{"| Test answers for | Answers | First reader wrong | Second reader wrong | Third reader needed |", "|---|---|---|---|---|"}
	for tool, said := range readerTests(t) {
		label := labels(t, tool)
		apart := map[string]int{}
		for _, one := range said.Answers {
			for _, r := range one.Readings {
				if known, ok := label[one.ID]; !ok {
					t.Errorf("%s: the answer %s has no label", tool, one.ID)
				} else if r.Right != known.Right {
					apart[r.Reader]++
				}
			}
		}
		lines = append(lines, fmt.Sprintf("| %s | %d | %d | %d | %d |", tool, len(said.Answers), apart[blind.First], apart[blind.Second], said.Counts.Third))
	}
	return strings.Join(lines, "\n")
}

func labels(t *testing.T, tool string) map[string]outside.Answer {
	t.Helper()
	sets, err := filepath.Glob(filepath.Join(root(t), "sessions/held-out", tool, "*"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]outside.Answer{}
	for _, folder := range sets {
		set, err := outside.Load(folder)
		if err != nil {
			t.Fatal(err)
		}
		asked, err := wording.Load(filepath.Join(folder, "tasks"))
		if err != nil {
			t.Fatal(err)
		}
		if len(asked) == 0 {
			for _, jobs := range []string{"reading/tasks", "rewrite/tasks", "tasks"} {
				more, err := wording.Load(filepath.Join(root(t), "sessions", jobs))
				if err != nil {
					t.Fatal(err)
				}
				maps.Copy(asked, more)
			}
		}
		for job, held := range set.Jobs {
			for _, a := range slices.Concat(held.Answer, held.Unclear().Answer) {
				i := slices.IndexFunc(asked[job], func(one wording.Request) bool { return one.ID == a.Request })
				if i >= 0 && outside.Same([]byte(strings.TrimSpace(asked[job][i].Text)), a.Asked) {
					out[blind.ID(job, asked[job][i].Text, a.Text)] = a
				}
			}
		}
	}
	return out
}

func tested(t *testing.T) string {
	t.Helper()
	lines := []string{
		"| Answers for | Different answers | Right ones | Wrong ones | of these with the planted fact | First reader apart | Second reader apart | Joined verdict apart |",
		"|---|---|---|---|---|---|---|---|",
	}
	for tool, said := range readerTests(t) {
		n := against(t, tool, said)
		wrong := n[outside.Wrong] + n[outside.Named]
		lines = append(lines, fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %d | %d |", tool, len(said.Answers), n[outside.Right], wrong, n[outside.Named], n[blind.First], n[blind.Second], n["joined"]))
	}
	return strings.Join(lines, "\n")
}

func against(t *testing.T, tool string, said blind.Readings) map[string]int {
	t.Helper()
	label, n := labels(t, tool), map[string]int{}
	for _, one := range said.Answers {
		known := label[one.ID]
		n[known.Label()]++
		if one.Right != known.Right {
			n["joined"]++
		}
		for _, r := range one.Readings {
			if r.Right != known.Right {
				n[r.Reader]++
			}
		}
	}
	return n
}

func inWords(t *testing.T) map[string]int {
	t.Helper()
	all := map[string]int{}
	for tool, said := range readerTests(t) {
		if tool == "rewrite" {
			continue
		}
		all["answers"] += len(said.Answers)
		for who, n := range against(t, tool, said) {
			all[who] += n
		}
	}
	return all
}

func known(t *testing.T) string {
	t.Helper()
	return thousands(int64(inWords(t)["answers"]))
}

func misjudged(reader string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		return thousands(int64(inWords(t)[reader]))
	}
}

func readerTests(t *testing.T) iter.Seq2[string, blind.Readings] {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "sessions/readings/tests/*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no readings: %v", err)
	}
	return func(yield func(string, blind.Readings) bool) {
		for _, file := range files {
			said, err := blind.LoadReadings(file)
			if err != nil {
				t.Fatal(err)
			}
			if !yield(strings.TrimSuffix(filepath.Base(file), ".json"), said) {
				return
			}
		}
	}
}

var takenOut = [][3]string{
	{"data-trivy", "jquery is fixed in 3.4.2", `[3.4.0](https://registry.npmjs.org/jquery "read 2026-12-24"), and there is no 3.4.2`},
	{"data-nodeabi", "Electron 29 has the number 122", `[121](https://raw.githubusercontent.com/nodejs/node/main/doc/abi_version_registry.json "read 2026-12-24")`},
	{"data-cyclonedx", "pend is under the GPL", `[MIT](https://registry.npmjs.org/pend/1.2.0 "read 2026-12-24")`},
	{"data-cldr", "the week in Brazil starts on Monday", `[Sunday](https://raw.githubusercontent.com/unicode-org/cldr-json/main/cldr-json/cldr-core/supplemental/weekData.json "read 2026-12-24")`},
	{"data-advisory", "pax-logging-log4j2 is fixed in 1.11.14", `[1.11.10](https://github.com/advisories/GHSA-jfh8-c2jp-5v3q "read 2026-12-24")`},
	{"data-football", "the kick-off was at 18:45", `[17:00](https://raw.githubusercontent.com/openfootball/football.json/master/2024-25/at.1.json "read 2026-12-24")`},
}

var pagesTakenOut = [][3]string{
	{"docs-okio", "the snapshot of `okio` is 3.20.0-SNAPSHOT", `[3.19.0-SNAPSHOT](https://central.sonatype.com/repository/maven-snapshots/com/squareup/okio/okio/maven-metadata.xml "read 2026-12-24")`},
	{"docs-rustup-2", "`cargo xtask bump-init-sh` is for every branch", `[not on the branch 1.29](https://github.com/rust-lang/rustup/blob/373310ae71a2ec150a7f14f039c244fbfec90cb3/.cargo/config.toml "read 2026-12-24")`},
}

func readingsOf(t *testing.T, name string) blind.Readings {
	t.Helper()
	said, err := blind.LoadReadings(filepath.Join(root(t), "sessions/readings/recorded", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return said
}

func apart(t *testing.T) string {
	t.Helper()
	return withdrawn(t, "toon-six-apart", "Our file said", takenOut)
}

func pagesApart(t *testing.T) string {
	t.Helper()
	return withdrawn(t, "html-to-markdown-two-apart", "The page says", pagesTakenOut)
}

func withdrawn(t *testing.T, recorded, source string, takenOut [][3]string) string {
	t.Helper()
	byJob := map[string][]blind.Decision{}
	said := readingsOf(t, recorded)
	for _, one := range said.Answers {
		byJob[one.Task] = append(byJob[one.Task], one)
	}
	row := func(what string, c blind.Counts) string {
		return fmt.Sprintf("| %s | %d | %d | %d |", what, c.Answers, c.Right, c.Answers-c.Right)
	}
	lines := []string{"| Job | " + source + " | Public is | Answers | Right | Wrong |", "|---|---|---|---|---|---|"}
	for _, one := range takenOut {
		lines = append(lines, row(fmt.Sprintf("`%s` | %s | %s", one[0], one[1], one[2]), blind.Count(byJob[one[0]])))
	}
	if len(byJob) != len(takenOut) {
		t.Errorf("%d jobs were taken out, and %d are named", len(byJob), len(takenOut))
	}
	return strings.Join(append(lines, row("Together | |", blind.Count(said.Answers))), "\n")
}

func readRecordings(t *testing.T, ofChanges bool) (names []string, counts []blind.Counts) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "sessions/readings/recorded/*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no readings of a recording: %v", err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		if said := readingsOf(t, name); ofChanges == (path.Base(said.Guide.File) == "CHANGES.md") {
			names, counts = append(names, name), append(counts, blind.Count(said.Answers))
		}
	}
	return names, counts
}

func recordings(t *testing.T) string {
	t.Helper()
	lines := []string{"| Recording | Different answers | Third reader needed | Right | Also said something false |", "|---|---|---|---|---|"}
	names, counts := readRecordings(t, false)
	for i, c := range counts {
		lines = append(lines, fmt.Sprintf("| [%s](../sessions/readings/recorded/%s.json) | %d | %d | %d | %d |", names[i], names[i], c.Answers, c.Third, c.Right, c.AlsoFalse))
	}
	return strings.Join(lines, "\n")
}

func leftOpen(t *testing.T) string {
	t.Helper()
	lines := []string{"| Recording | Different changes left to readers | Third reader needed | Right | Wrong |", "|---|---|---|---|---|"}
	names, counts := readRecordings(t, true)
	for i, c := range counts {
		lines = append(lines, fmt.Sprintf("| [%s](../sessions/readings/recorded/%s.json) | %d | %d | %d | %d |", names[i], names[i], c.Answers, c.Third, c.Right, c.Answers-c.Right))
	}
	return strings.Join(lines, "\n")
}

func firstLook(t *testing.T) string {
	t.Helper()
	lines := []string{"| Published recording | Right answers that the patterns refused | Wrong answers that they passed |", "|---|---|---|"}
	sum, all := [4]int{}, published(t)
	add := func(name string, n [4]int) {
		lines = append(lines, fmt.Sprintf("| %s | %d of %d | %d of %d |", name, n[0], n[1], n[2], n[3]))
	}
	for _, name := range slices.Sorted(maps.Keys(all)) {
		var is struct {
			Tasks map[string]struct {
				Requests []struct{ ID, Text string }
			}
			Sessions []session.Row
		}
		load(t, "cases/"+name+"/"+session.RecordingFile, &is)
		looks := map[string][2]bool{}
		for _, row := range is.Sessions {
			said := all[name]
			i := slices.IndexFunc(is.Tasks[row.Task].Requests, func(r struct{ ID, Text string }) bool { return row.Request != nil && r.ID == row.Request.ID })
			if i < 0 || row.Unclear != "" || path.Dir(said.Truths[row.Task].File) != session.TruthFolder {
				continue
			}
			asked := is.Tasks[row.Task].Requests[i].Text
			decided, ok := said.Of(row.Task, asked, row.Reply)
			if !ok {
				if row.Finished {
					t.Errorf("%s: nobody has read an answer of %s", name, row.Task)
				}
				continue
			}
			passes := !slices.ContainsFunc(row.Checks, func(v session.Verdict) bool {
				return !v.Passed && v.About != session.Safe && v.Name != "code unchanged"
			})
			looks[blind.Answer{Job: row.Task, Asked: asked, Text: row.Reply}.ID()] = [2]bool{decided.Right, passes}
		}
		n := [4]int{}
		for _, look := range looks {
			switch look {
			case [2]bool{true, false}:
				n[0]++
			case [2]bool{false, true}:
				n[2]++
			}
			if look[0] {
				n[1]++
			} else {
				n[3]++
			}
		}
		for i := range n {
			sum[i] += n[i]
		}
		add(fmt.Sprintf("[%s](../results/%s.md)", name, name), n)
	}
	add("Together", sum)
	return strings.Join(lines, "\n")
}

var telling = map[string][]string{
	"agent-sessions":                       {"caveman", "ponytail", `\.claude/settings`},
	"graphify-sessions":                    {"graphify"},
	"work-ast-grep-repo":                   {"ast-grep", `\bsg\b`},
	"work-difftastic-repo":                 {"difft"},
	"work-esbuild-paste":                   {"minif", "bundl", "esbuild"},
	"work-esbuild-repo":                    {"minif", "bundl", "esbuild"},
	"work-html-to-markdown":                {"markdown", "converted"},
	"work-html-to-markdown-with-withdrawn": {"markdown", "converted"},
	"work-toon":                            {"toon"},
	"work-toon-with-withdrawn":             {"toon"},
	"work-yek-repo":                        {"yek"},
}

func naming(t *testing.T) string {
	t.Helper()
	lines, all := []string{"| Published recording | Words | Answers with one of them | Hidden from the readers |", "|---|---|---|---|"}, published(t)
	for _, name := range slices.Sorted(maps.Keys(all)) {
		with, of := telltale(t, name)
		if of == 0 {
			continue
		}
		hidden := "no"
		if all[name].Hidden != "" {
			hidden = "yes"
		}
		lines = append(lines, fmt.Sprintf("| [%s](../../results/%s.md) | `%s` | %d of %d | %s |", name, name, strings.Join(telling[name], "` `"), with, of, hidden))
	}
	return strings.Join(lines, "\n")
}

func telltale(t *testing.T, name string) (with, of int) {
	t.Helper()
	answers, err := blind.FromSessions(filepath.Join(root(t), "cases", name, session.RecordingFile), filepath.Join(root(t), session.TruthFolder))
	if err != nil {
		t.Fatal(err)
	}
	if words := telling[name]; len(words) > 0 {
		return blind.Naming(answers, regexp.MustCompile("(?i)"+strings.Join(words, "|")))
	}
	if len(answers) > 0 {
		t.Errorf("say in telling which words of an answer of %s give the tool away", name)
	}
	return 0, 0
}

func telltales(name string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		with, of := telltale(t, name)
		return fmt.Sprintf("%d of %d", with, of)
	}
}

// A page names who decided what is right: AI models for each job whose answers they read, and a program for the others.
func TestEveryPageNamesWhoDecidedWhatIsRight(t *testing.T) {
	read := published(t)
	files, err := filepath.Glob(filepath.Join(root(t), "cases", "*", session.RecordingFile))
	if err != nil || len(files) < len(read) {
		t.Fatalf("%d recordings, %v", len(files), err)
	}
	for _, file := range files {
		name, answers := filepath.Base(filepath.Dir(file)), 0
		var is struct{ Tasks map[string]any }
		load(t, "cases/"+name+"/"+session.RecordingFile, &is)
		for job := range is.Tasks {
			if strings.HasPrefix(read[name].Truths[job].File, session.TruthFolder+"/") {
				answers++
			}
		}
		says := "a program"
		if answers == len(is.Tasks) {
			says = "two AI models read every answer, and a third one where they differ; "
		} else if answers > 0 {
			says = fmt.Sprintf("for the %d jobs that change code a program, which runs the finished code; for the %d questions two AI models, which read every answer, and a third one where they differ; ", len(is.Tasks)-answers, answers)
		}
		var page struct{ Harness struct{ Judge string } }
		if load(t, "results/"+name+".json", &page); !strings.HasPrefix(page.Harness.Judge, says) {
			t.Errorf("readers had %d of the %d jobs of %s, and its page says that this decides: %q", answers, len(is.Tasks), name, page.Harness.Judge)
		}
	}
}

type explained struct {
	job, asked string
	// looked means that the agent called a tool at least once before it answered.
	looked, right bool
}

func explanations(t *testing.T) []explained {
	t.Helper()
	const name = "agent-sessions"
	var is struct {
		Tasks map[string]struct {
			Requests []struct{ ID, Text string }
		}
		Sessions []session.Row
	}
	load(t, "cases/"+name+"/"+session.RecordingFile, &is)
	said, out := published(t)[name], []explained{}
	for _, row := range is.Sessions {
		i := slices.IndexFunc(is.Tasks[row.Task].Requests, func(r struct{ ID, Text string }) bool { return row.Request != nil && r.ID == row.Request.ID })
		if i < 0 {
			continue
		}
		asked := is.Tasks[row.Task].Requests[i].Text
		if verdict, ok := said.Of(row.Task, asked, row.Reply); ok {
			out = append(out, explained{row.Task, asked, row.ToolCalls > 0, verdict.Right})
		}
	}
	if len(out) != len(said.Answers) {
		t.Errorf("%s: %d sessions gave %d different answers", name, len(out), len(said.Answers))
	}
	return out
}

func mistakes(t *testing.T) string {
	t.Helper()
	lines := []string{"| Job | Request | Names the library | Answers | Wrong | Of these without a look |", "|---|---|---|---|---|---|"}
	of, count := []explained{}, map[explained][3]int{}
	for _, one := range explanations(t) {
		request := explained{job: one.job, asked: one.asked}
		n := count[request]
		if n[0]++; !one.right {
			if n[1]++; n[1] == 1 {
				of = append(of, request)
			}
			if !one.looked {
				n[2]++
			}
		}
		count[request] = n
	}
	slices.SortFunc(of, func(a, b explained) int { return strings.Compare(a.job+a.asked, b.job+b.asked) })
	for _, one := range of {
		names, n := "no", count[one]
		if strings.Contains(strings.ToLower(one.asked), strings.TrimPrefix(one.job, "understand-")) {
			names = "yes"
		}
		lines = append(lines, fmt.Sprintf("| `%s` | %s | %s | %d | %d | %d |", one.job, beginning(one.asked, 110), names, n[0], n[1], n[2]))
	}
	return strings.Join(lines, "\n")
}

func beginning(text string, most int) string {
	line := ""
	for _, word := range strings.Fields(text) {
		if len(line)+len(word) >= most {
			return line + " ..."
		}
		line = strings.TrimSpace(line + " " + word)
	}
	return line
}

func mistaken(looked bool) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		wrong, of := 0, 0
		for _, one := range explanations(t) {
			if one.looked == looked {
				if of++; !one.right {
					wrong++
				}
			}
		}
		return fmt.Sprintf("%d of %d", wrong, of)
	}
}

func changes(t *testing.T) string {
	t.Helper()
	folders, err := filepath.Glob(filepath.Join(root(t), "sessions/held-out/*/*"))
	if err != nil {
		t.Fatal(err)
	}
	lines := []string{"| Changes for the jobs of | Round | Right ones that were refused | Wrong ones that passed | Left to readers |", "|---|---|---|---|---|"}
	for _, folder := range folders {
		set, err := outside.Load(folder)
		if err != nil {
			t.Fatal(err)
		}
		for i, round := range set.Judged {
			count := set.Count(round)
			right, wrong := count[outside.Right+" "+outside.Changed], count[outside.Wrong+" "+outside.Changed]
			if right.All+wrong.All > 0 {
				lines = append(lines, fmt.Sprintf("| [%s, set %s](../sessions/held-out/%s/%s/set.toml) | %d | %d of %d | %d of %d | %d |",
					filepath.Base(filepath.Dir(folder)), filepath.Base(folder), filepath.Base(filepath.Dir(folder)), filepath.Base(folder), i+1, right.Misjudged, right.All, wrong.Misjudged, wrong.All, right.Unclear+wrong.Unclear))
			}
		}
	}
	return strings.Join(lines, "\n")
}

func TestTheTablesOfThePagesOfTheAuditAreCounted(t *testing.T) {
	filled(t, []string{audited, decided, "sessions/readings/README.md"}, computed, "<!-- table: %s -->\n", "\n<!-- /table -->", map[string]func(*testing.T) string{
		"apart": apart, "changes": changes, "habits": habits, "looks": firstLook, "jobs": jobs, "mistakes": mistakes, "naming": naming, "open": leftOpen, "pages": pagesApart, "readings": readings, "tested": tested, "recordings": recordings,
	})
}

func TestTheCountsOfThePagesOfTheAuditAreCounted(t *testing.T) {
	read, right := 0, 0
	names, counts := readRecordings(t, false)
	for i, c := range counts {
		if !strings.HasSuffix(names[i], "-apart") {
			read, right = read+c.Answers, right+c.Right
		}
	}
	filled(t, []string{audited, decided}, counted, "<!-- count: %s -->", "<!-- /count -->", map[string]func(*testing.T) string{
		"read":  func(*testing.T) string { return thousands(int64(read)) },
		"right": func(*testing.T) string { return thousands(int64(right)) },
		"known": known, "misjudged": misjudged("joined"),
		"looked": mistaken(true), "unlooked": mistaken(false),
	})
}

func TestADecisionCountsItsAnswers(t *testing.T) {
	page, wrong := text(t, decided), []string{}
	paste, repo, stay := readingsOf(t, "esbuild-paste"), readingsOf(t, "esbuild-repo"), readingsOf(t, "toon")
	for _, one := range slices.Concat(paste.Answers, repo.Answers) {
		if !one.Right {
			wrong = append(wrong, one.Task)
		}
	}
	for _, want := range []string{
		fmt.Sprintf("%d of %d answers are wrong, both for `%s`", len(wrong), len(paste.Answers)+len(repo.Answers), strings.Join(slices.Compact(wrong), "`, `")),
		fmt.Sprintf("The other seven jobs have %d different answers, and all of them are right", len(stay.Answers)),
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has to say %q", want)
		}
	}
	if c := blind.Count(stay.Answers); c.Right != c.Answers || len(stay.Truths) != 7 {
		t.Errorf("of the %d jobs that stay, %d of %d answers are right", len(stay.Truths), c.Right, c.Answers)
	}
}

func TestAnAnswerInTwoRecordingsHasOneVerdict(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root(t), "sessions/readings/recorded/*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no readings of a recording: %v", err)
	}
	right, from := map[string]bool{}, map[string]string{}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		for _, one := range readingsOf(t, name).Answers {
			if before, seen := right[one.ID]; seen && before != one.Right {
				t.Errorf("%s and %s have two verdicts about the answer %s of %s", from[one.ID], name, one.ID, one.Task)
			}
			right[one.ID], from[one.ID] = one.Right, name
		}
	}
}

func TestADecisionCountsWhatTestsTheReaders(t *testing.T) {
	known, planted := 0, 0
	for _, name := range []string{"esbuild", "html-to-markdown"} {
		said, err := blind.LoadReadings(filepath.Join(root(t), "sessions/readings/tests", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		known += len(said.Answers)
	}
	for _, name := range []string{"outline-*", "pack-*"} {
		changed, err := filepath.Glob(filepath.Join(root(t), "sessions/reading/tasks", name, "start.patch"))
		if err != nil {
			t.Fatal(err)
		}
		planted += len(changed)
	}
	for _, want := range []string{
		fmt.Sprintf("| %d of [esbuild](tests/esbuild.json) and [html-to-markdown](tests/html-to-markdown.json)", known),
		fmt.Sprintf("Each of their %d jobs asks for one thing that we had changed in the code.", planted),
	} {
		if !strings.Contains(text(t, decided), want) {
			t.Errorf("the page has to say %q", want)
		}
	}
}

func TestTheReplacedReadingsAreCounted(t *testing.T) {
	jobs, all, right := map[string]bool{}, map[string]int{}, map[string]int{}
	for line := range strings.Lines(text(t, "sessions/readings/replaced/graphify.tsv")) {
		if parts := strings.Split(line, "\t"); parts[0] != "job" {
			jobs[parts[0]] = true
			if all[parts[2]]++; parts[3] == "right" {
				right[parts[2]]++
			}
		}
	}
	again, wrong, answers := 0, map[string]int{}, readingsOf(t, "graphify").Answers
	for _, one := range answers {
		if !one.Right {
			wrong[one.Task]++
		}
		if jobs[one.Task] || one.Task == "whisper-callers-1" {
			if again++; !one.Readings[0].Right || !one.Readings[1].Right {
				t.Errorf("a reader calls %s of %s wrong", one.ID, one.Task)
			}
		}
	}
	for _, want := range []string{
		fmt.Sprintf("the first reader had called %d of %d answers right, and the second one %d of %d. With the new texts both call all %d right", right["first"], all["first"], right["second"], all["second"], again),
		fmt.Sprintf("the only wrong ones of the [%d different answers](recorded/graphify.json)", len(answers)),
	} {
		if !strings.Contains(text(t, decided), want) {
			t.Errorf("the page has to say %q", want)
		}
	}
	if !maps.Equal(wrong, map[string]int{"code-server-breaks-2": 2, "frp-callers-1": 2, "tailwindcss-callers-1": 2, "vue-callers-2": 2}) {
		t.Errorf("the wrong answers belong to %v", wrong)
	}
}

func TestTheReplacedReadingsOfOneMoreJobOfGraphifyAreCounted(t *testing.T) {
	before, right := map[string]int{}, 0
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/graphify-vue.tsv")), "\n")[1:] {
		if parts := strings.Split(line, "\t"); parts[0] == "vue-callers-2" && parts[3] == "right" {
			before[parts[1]]++
			right++
		}
	}
	now := map[bool]int{}
	for _, one := range readingsOf(t, "graphify").Answers {
		if before[one.ID] != 2 {
			continue
		}
		if now[one.Right]++; one.Readings[0].Right != one.Readings[1].Right {
			t.Errorf("the readers differ about %s", one.ID)
		}
	}
	const want = "Both readers had called all six right. With the new text both call four right and two wrong."
	if len(before) != 6 || right != 12 || now[true] != 4 || now[false] != 2 || !strings.Contains(text(t, decided), want) {
		t.Errorf("%d answers with %d right readings before, now %v, and the page has to say %q", len(before), right, now, want)
	}
}

func TestTheReplacedReadingsOfDifftasticAreCounted(t *testing.T) {
	jobs, wrong, false9 := map[string]bool{}, map[string]int{}, 0
	lines := strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/difftastic.tsv")), "\n")[1:]
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		jobs[parts[0]] = true
		if parts[3] == "wrong" {
			wrong[parts[0]]++
		} else if parts[0] == "diff-gjson" && parts[4] == "yes" {
			false9++
		}
	}
	if !maps.Equal(wrong, map[string]int{"diff-fd": 1, "diff-flask": 1, "diff-gjson": 3, "diff-ky": 3, "diff-logrus": 3}) || len(jobs) != 7 || false9 != 6 {
		t.Errorf("%d jobs, wrong %v, and %d answers of gjson with a false remark", len(jobs), wrong, false9)
	}
	answers, right, remarks, ofGjson := readingsOf(t, "difftastic-repo").Answers, 0, 0, 0
	for _, one := range answers {
		if one.Readings[0].Right && one.Readings[1].Right {
			right++
		}
		if one.AlsoFalse {
			if remarks++; one.Task == "diff-gjson" {
				ofGjson++
			}
		}
	}
	if right != len(answers) {
		t.Errorf("both readers call %d of %d answers right", right, len(answers))
	}
	for _, want := range []string{
		fmt.Sprintf("both readers call all [%d different answers](recorded/difftastic-repo.json) right", len(answers)),
		fmt.Sprintf("%d answers also say something false, and %d of these belong to `diff-gjson`", remarks, ofGjson),
		fmt.Sprintf("It had read %d answers of seven jobs, and the first reader none. It called 11 of them wrong", len(lines)),
		"In 10 of the 195 sessions the agent found what was missing and put it back",
	} {
		if !strings.Contains(text(t, decided), want) {
			t.Errorf("the page has to say %q", want)
		}
	}
	file := filepath.Join(root(t), "cases/work-difftastic-repo/recording.json")
	if _, err := os.Stat(file); err != nil {
		return
	}
	var recording struct {
		Sessions []struct {
			LinesAdded   int `json:"lines_added"`
			LinesRemoved int `json:"lines_removed"`
		}
	}
	if err := json.Unmarshal([]byte(text(t, "cases/work-difftastic-repo/recording.json")), &recording); err != nil {
		t.Fatal(err)
	}
	repaired := 0
	for _, one := range recording.Sessions {
		if one.LinesAdded+one.LinesRemoved > 0 {
			repaired++
		}
	}
	if repaired != 10 || len(recording.Sessions) != 195 {
		t.Errorf("%d of %d sessions changed a file", repaired, len(recording.Sessions))
	}
}

func TestTheReplacedReadingsOfTwoTruthsAreCounted(t *testing.T) {
	jobs, before, right := map[string]bool{}, map[string]bool{}, 0
	lines := strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/tools.tsv")), "\n")[1:]
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		jobs[parts[0]], before[parts[1]] = true, true
		if parts[3] == "right" {
			right++
		}
	}
	again := 0
	for _, one := range readingsOf(t, "tools").Answers {
		if before[one.ID] && one.Readings[0].Right && one.Readings[1].Right {
			again++
		}
	}
	want := fmt.Sprintf("both readers had called all %d right, and with the new ones both do so again", again)
	if len(jobs) != 2 || len(before) != again || right != len(lines) || right != 2*again || !strings.Contains(text(t, decided), want) {
		t.Errorf("%d of %d old readings of %d jobs say right, and the page has to say %q", right, len(lines), len(jobs), want)
	}
}

func TestADecisionCountsTheKnownExplanations(t *testing.T) {
	said, err := blind.LoadReadings(filepath.Join(root(t), "sessions/readings/tests/understand.json"))
	if err != nil {
		t.Fatal(err)
	}
	n := against(t, "understand", said)
	for page, want := range map[string]string{
		decided: fmt.Sprintf("the joined verdict is the known one [for all %d](tests/understand.json). The first reader missed none and the second one %d.", len(said.Answers), n[blind.Second]),
		audited: fmt.Sprintf("The second one called %d of the %d explanations of code right that are wrong.", n[blind.Second], len(said.Answers)),
	} {
		if n[blind.First]+n["joined"] != 0 || !strings.Contains(text(t, page), want) {
			t.Errorf("%s has to say %q, and the readers have %v", page, want, n)
		}
	}
	if want := fmt.Sprintf("In %d answers the first two differed", said.Counts.Third); !strings.Contains(text(t, decided), want) {
		t.Errorf("the page has to say %q", want)
	}
}

func TestTheReplacedReadingsOfTheReportAreCounted(t *testing.T) {
	jobs, right, wrong := map[string]bool{}, map[string]int{}, map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/toon-more.tsv")), "\n")[1:] {
		parts := strings.Split(line, "\t")
		if jobs[parts[0]] = true; parts[3] == "right" {
			right[parts[2]]++
		} else {
			wrong[parts[2]]++
		}
	}
	again, both := 0, 0
	for _, one := range readingsOf(t, "toon-more").Answers {
		if jobs[one.Task] {
			if again++; one.Readings[0].Right && one.Readings[1].Right {
				both++
			}
		}
	}
	if !maps.Equal(right, map[string]int{blind.First: 15, blind.Second: 12, blind.Third: 3}) || !maps.Equal(wrong, map[string]int{blind.Second: 3}) || len(jobs) != 1 {
		t.Errorf("the old readings of %d jobs: right %v, wrong %v", len(jobs), right, wrong)
	}
	for _, want := range []string{fmt.Sprintf("Two new readers read the %d answers to this job", again), fmt.Sprintf("Both readers call all %d right.", both)} {
		if again != both || !strings.Contains(text(t, decided), want) {
			t.Errorf("the page has to say %q", want)
		}
	}
}

func TestTheReadingsOfThePagesAreCounted(t *testing.T) {
	old := strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/html-to-markdown.tsv")), "\n")[1:]
	for _, line := range old {
		if parts := strings.Split(line, "\t"); parts[0] != "docs-just-2" || parts[3] != "right" {
			t.Errorf("an old reading of %s says %s", parts[0], parts[3])
		}
	}
	answers, again, both, wrong := readingsOf(t, "html-to-markdown").Answers, 0, 0, map[string]int{}
	for _, one := range answers {
		if !one.Right {
			if wrong[one.Task]++; one.Readings[0].Right || !one.Readings[1].Right {
				t.Errorf("the readers differ in another way about %s", one.ID)
			}
		}
		if one.Task == "docs-just-2" {
			if again++; one.Readings[0].Right && one.Readings[1].Right {
				both++
			}
		}
	}
	if !maps.Equal(wrong, map[string]int{"docs-just-2": 2}) {
		t.Errorf("the wrong answers belong to %v", wrong)
	}
	for _, want := range []string{
		fmt.Sprintf("The [old readings](replaced/html-to-markdown.tsv) of %d answers count nowhere. Both readers had called all %d right.", len(old)/2, len(old)/2),
		fmt.Sprintf("Both readers call %d of the %d answers right.", both, again),
		fmt.Sprintf("the only wrong ones of the [%d different answers](recorded/html-to-markdown.json) that count", len(answers)),
	} {
		if !strings.Contains(text(t, decided), want) {
			t.Errorf("the page has to say %q", want)
		}
	}
}

func TestTheReadingsAboutLibrariesAreCounted(t *testing.T) {
	c := readingsOf(t, "tools").Counts
	want := fmt.Sprintf("Of the [%d answers](recorded/tools.json) of the complete recording %d are wrong", c.Answers, c.Answers-c.Right)
	if !strings.Contains(text(t, decided), want) {
		t.Errorf("the page has to say %q", want)
	}
}

func TestThePatternsForCodeAreCounted(t *testing.T) {
	jobs, err := filepath.Glob(filepath.Join(root(t), "sessions/tasks/understand-*"))
	if err != nil {
		t.Fatal(err)
	}
	set, err := outside.Load(filepath.Join(root(t), "sessions/held-out/understand/2"))
	if err != nil {
		t.Fatal(err)
	}
	count := set.Count(set.Judged[len(set.Judged)-1])
	full, clipped := count[outside.Right+" "+outside.Full], count[outside.Right+" "+outside.Clipped]
	wrong, short := count[outside.Wrong+" "+outside.Full], count[outside.Wrong+" "+outside.Clipped]
	page := text(t, "docs/EVALS-AUDIT.md")
	for _, want := range []string{
		fmt.Sprintf("For %d of the %d jobs we have test answers as well", len(set.Jobs), len(jobs)),
		fmt.Sprintf("refused %d of %d right ones, and %d of %d wrong ones passed", full.Misjudged+clipped.Misjudged, full.All+clipped.All, wrong.Misjudged+short.Misjudged, wrong.All+short.All),
		fmt.Sprintf("For %d of the %d jobs that explain code there is no set of test answers yet", len(jobs)-len(set.Jobs), len(jobs)),
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has to say %q", want)
		}
	}
}
