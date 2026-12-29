package docs

import (
	"fmt"
	"iter"
	"maps"
	"math"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/outside"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
	"github.com/versatile-sh/ai-tool-bench/internal/wording"
)

const (
	audited       = "docs/EVALS-AUDIT.md"
	decided       = "sessions/readings/DECISIONS.md"
	twoWays       = "sessions/readings/TWO-READINGS.md"
	neverRecorded = "example-plan"
)

const (
	aboutAnswers = "GUIDE.md"
	aboutUnclear = "CHANGES.md"
	aboutPassed  = "PASSED.md"
)

var ourJobs = []struct{ what, folder, begins, decides string }{
	{"Coding jobs: repair something", "sessions/tasks", "fix-", "hidden tests that run the code, and readers"},
	{"Coding jobs: build something", "sessions/tasks", "build-", "hidden tests that run the code, and readers"},
	{"Coding jobs: explain code", "sessions/tasks", "understand-", "readers"},
	{"esbuild: a pasted file", "sessions/reading/tasks", "minify-paste-", "readers"},
	{"esbuild: a whole project", "sessions/reading/tasks", "minify-repo-", "readers; in 7 of the 13 jobs tests that run the code as well"},
	{"html-to-markdown: a page", "sessions/reading/tasks", "docs-", "readers"},
	{"TOON: a file with data", "sessions/reading/tasks", "data-", "readers"},
	{"Our own form: a file with data", "sessions/flavors/tasks", "data-", "readers"},
	{"Our own form: a file that had not been used", "sessions/flavors-confirm/tasks", "confirm-", "readers"},
	{"Our own form of a pasted log: a log", "sessions/pasted-log/tasks", "log-", "readers"},
	{"Our own form of a web page: a page", "sessions/web-page/tasks", "page-", "readers"},
	{"A saved page that cannot be fetched again", "sessions/web-page-offline/tasks", "saved-", "readers"},
	{"ast-grep: the outline of a project", "sessions/reading/tasks", "outline-", "readers"},
	{"yek: a packed project", "sessions/reading/tasks", "pack-", "readers"},
	{"difftastic: a change", "sessions/reading/tasks", "diff-", "readers"},
	{"Graphify: how a project hangs together", "sessions/graphify", "", "readers"},
	{"comby and codemod: one change in many places", "sessions/rewrite/tasks", "", "a list of all places from the parser of the language, and tests; readers where the list does not know a text"},
	{"comby: one change in many places, 24 more projects", "sessions/comby-again/tasks", "", "a list of all places from the parser of the language, and tests where the project has some that run without its packages"},
	{"Three forms of a request, a test of its own", "sessions/wording/tasks", "", "hidden tests that run the code"},
	{"Our sentences about holes: finish a small service", "sessions/holes/tasks", "", "a program that attacks the finished service, and then uses it as its page promises"},
	{"The lighter start again: repair something", "sessions/small-start-again/tasks", "fix-", "hidden tests that run the code, and readers"},
	{"The lighter start again: explain code", "sessions/small-start-again/tasks", "understand-", "readers"},
	{"The lighter start where a part could be missed: write a file for Claude Code", "sessions/small-start-missing/tasks", "setup-", "a program that uses the file as Claude Code would, and readers"},
	{"The lighter start where a part could be missed: review a change", "sessions/small-start-missing/tasks", "review-", "readers"},
	{"Our sentences about defects: review a small program", "sessions/defects/tasks", "", "a program that knows the planted mistakes and their places, and readers for the other reports"},
	{"ai-memory: a new session after an old one", "sessions/memory/tasks", "", "hidden tests that run the code, and readers"},
}

func everyRequest(t *testing.T) (byFolder map[string]map[string][]wording.Request, all []wording.Text) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "sessions", "*", "tasks"))
	if err != nil {
		t.Fatal(err)
	}
	files = slices.DeleteFunc(files, func(folder string) bool { return filepath.Base(filepath.Dir(folder)) == neverRecorded })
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
	folder, held := tool, "*"
	if tool == passed {
		folder, held = "esbuild", "[345]"
	}
	finished := tool == passed || tool == coding
	sets, err := filepath.Glob(filepath.Join(root(t), "sessions/held-out", folder, held))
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
			all := slices.Concat(held.Answer, held.Unclear().Answer)
			if finished {
				whole, err := held.Finished()
				if err != nil {
					t.Fatal(err)
				}
				all = whole.Answer
			}
			for _, a := range all {
				i := slices.IndexFunc(asked[job], func(one wording.Request) bool { return one.ID == a.Request })
				if i >= 0 && outside.Same([]byte(strings.TrimSpace(asked[job][i].Text)), a.Asked) {
					out[blind.ID(job, asked[job][i].Text, a.Text)] = a
				}
			}
		}
	}
	return out
}

const (
	passed = "passed"
	coding = "coding"
)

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
		if tool == "rewrite" || tool == passed || tool == coding {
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

func readRecordings(t *testing.T, guide string) (names []string, counts []blind.Counts) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "sessions/readings/recorded/*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no readings of a recording: %v", err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		if said := readingsOf(t, name); path.Base(said.Guide.File) == guide {
			names, counts = append(names, name), append(counts, blind.Count(said.Answers))
		}
	}
	return names, counts
}

func recordings(t *testing.T) string {
	t.Helper()
	lines := []string{"| Recording | Different answers | Third reader needed | Right | Also said something false |", "|---|---|---|---|---|"}
	names, counts := readRecordings(t, aboutAnswers)
	for i, c := range counts {
		lines = append(lines, fmt.Sprintf("| [%s](../sessions/readings/recorded/%s.json) | %d | %d | %d | %d |", names[i], names[i], c.Answers, c.Third, c.Right, c.AlsoFalse))
	}
	return strings.Join(lines, "\n")
}

func leftOpen(t *testing.T) string {
	t.Helper()
	lines := []string{"| Recording | Different changes left to readers | Third reader needed | Right | Wrong |", "|---|---|---|---|---|"}
	names, counts := readRecordings(t, aboutUnclear)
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
		n := looks(t, name, all[name], session.TruthFolder)
		for i := range n {
			sum[i] += n[i]
		}
		add(fmt.Sprintf("[%s](../results/%s.md)", name, name), n)
	}
	add("Together", sum)
	return strings.Join(lines, "\n")
}

func overruled(t *testing.T) string {
	t.Helper()
	lines := []string{"| Published recording | Right changes that the check refused | Wrong changes that it passed |", "|---|---|---|"}
	all := published(t)
	for _, name := range slices.Sorted(maps.Keys(all)) {
		if n := looks(t, name, all[name], session.PassedFolder); n[1]+n[3] > 0 {
			lines = append(lines, fmt.Sprintf("| [%s](../results/%s.md) | %d of %d | %d of %d |", name, name, n[0], n[1], n[2], n[3]))
		}
	}
	return strings.Join(lines, "\n")
}

func looks(t *testing.T, name string, said blind.Readings, folder string) (n [4]int) {
	t.Helper()
	var is struct {
		Tasks map[string]struct {
			Requests []struct{ ID, Text string }
		}
		Sessions []session.Row
	}
	load(t, "cases/"+name+"/"+session.RecordingFile, &is)
	seen, ofCode := map[string][2]bool{}, folder == session.PassedFolder
	for _, row := range is.Sessions {
		i := slices.IndexFunc(is.Tasks[row.Task].Requests, func(r struct{ ID, Text string }) bool { return row.Request != nil && r.ID == row.Request.ID })
		if i < 0 || row.Unclear != "" || path.Dir(said.Truths[row.Task].File) != folder || row.NotJudged || ofCode && row.ReadAs == "" {
			continue
		}
		read := blind.ID(row.Task, is.Tasks[row.Task].Requests[i].Text, row.Reply)
		if ofCode {
			read = row.ReadAs
		}
		passes := !slices.ContainsFunc(row.Checks, func(v session.Verdict) bool {
			return !v.Passed && v.About != session.Safe && v.Name != "code unchanged"
		})
		decided, ok := said.Named(row.Task, read)
		switch {
		case ok:
			seen[read] = [2]bool{decided.Right, passes}
		case ofCode && passes, !ofCode && row.Finished:
			t.Errorf("%s: nobody has read what a session gave for %s", name, row.Task)
		}
	}
	for _, look := range seen {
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
	return n
}

var telling = map[string][]string{
	"agent-sessions":                       {"caveman", "ponytail", `\.claude/settings`},
	"graphify-2":                           {"graphify", "serena", "tokensave", "setsuzoku", "call map", "call graph", "code graph", "language server"},
	"graphify-2-callers":                   {"graphify", "serena", "tokensave", "setsuzoku", "call map", "call graph", "code graph", "language server"},
	"graphify-sessions":                    {"graphify"},
	"overall":                              {"setsuzoku", "graphify", "html-to-markdown", "flavou?r"},
	"overall-usual-start":                  {"setsuzoku", "graphify", "html-to-markdown", "flavou?r"},
	"short-replies-questions":              {"caveman", "setsuzoku", "statusline", `\.claude/settings`},
	"small-start":                          {"toolsearch", "subagent", `\bskills?\b`},
	"small-start-again":                    {"toolsearch", "subagent", `\bskills?\b`},
	"small-start-missing":                  {"toolsearch", "subagent", `\bskills?\b`},
	"work-ast-grep-repo":                   {"ast-grep", `\bsg\b`},
	"work-difftastic-repo":                 {"difft", "structural"},
	"work-esbuild-paste":                   {"minif", "bundl", "esbuild"},
	"work-esbuild-repo":                    {"minif", "bundl", "esbuild"},
	"work-flavors-confirm":                 {"flavou?r", "toon"},
	"work-flavors-json":                    {"flavou?r", "toon"},
	"work-html-to-markdown":                {"markdown", "converted"},
	"work-web-page":                        {"markdown", "converted"},
	"work-saved-forms":                     {"markdown", "converted"},
	"work-saved-text":                      {"markdown", "converted"},
	"work-html-to-markdown-with-withdrawn": {"markdown", "converted"},
	"work-pasted-log":                      {"logzip", "legend", "short form", "compressed"},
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

func telltales(names ...string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		var with, of int
		for _, name := range names {
			some, all := telltale(t, name)
			with, of = with+some, of+all
		}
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
		name, answers, both := filepath.Base(filepath.Dir(file)), 0, 0
		var is struct{ Tasks map[string]any }
		load(t, "cases/"+name+"/"+session.RecordingFile, &is)
		for job := range is.Tasks {
			switch path.Dir(read[name].Truths[job].File) {
			case session.TruthFolder:
				answers++
			case session.PassedFolder:
				both++
			}
		}
		says := "a program"
		switch {
		case answers == len(is.Tasks):
			says = "two AI models read every answer, and a third one where they differ; "
		case both == len(is.Tasks):
			says = "a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change; "
		case name == hurtTest:
			says = fmt.Sprintf("for the %d jobs that write a file a program and two AI models, and both have to say right: the program uses the file as Claude Code would, and the models read every change that it let pass; for the %d reviews the two models alone, which read every answer; a third one decides where they differ; ", both, answers)
		case both > 0:
			says = fmt.Sprintf("for the %d jobs that change code a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change that it let pass; for the %d questions the two models alone, which read every answer; a third one decides where they differ; ", both, answers)
		case answers > 0:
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
	answers := slices.DeleteFunc(slices.Clone(said.Answers), func(one blind.Decision) bool { return path.Dir(said.Truths[one.Task].File) != session.TruthFolder })
	if len(out) != len(answers) {
		t.Errorf("%s: %d sessions gave %d different answers", name, len(out), len(answers))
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
		"apart": apart, "changes": changes, "strict": strictTable, "habits": habits, "looks": firstLook, "overruled": overruled, "jobs": jobs, "mistakes": mistakes, "naming": naming, "open": leftOpen, "pages": pagesApart, "readings": readings, "tested": tested, "recordings": recordings,
	})
}

func TestTheCountsOfThePagesOfTheAuditAreCounted(t *testing.T) {
	read, right := 0, 0
	names, counts := readRecordings(t, aboutAnswers)
	for i, c := range counts {
		if !strings.HasSuffix(names[i], "-apart") {
			read, right = read+c.Answers, right+c.Right
		}
	}
	code := blind.Count(readingsOf(t, "esbuild-repo-passed").Answers)
	requests, jobs := inTwoWays(t)
	broken := brokenTests(t)
	breaks := len(slices.DeleteFunc(readingsOf(t, "esbuild-repo-passed").Answers, func(one blind.Decision) bool { return one.Right || broken[one.ID] == 0 }))
	filled(t, []string{audited, decided, twoWays}, counted, "<!-- count: %s -->", "<!-- /count -->", map[string]func(*testing.T) string{
		"twoways":     func(*testing.T) string { return thousands(int64(len(requests))) },
		"twojobs":     func(*testing.T) string { return thousands(int64(len(jobs))) },
		"codechanges": func(*testing.T) string { return thousands(int64(code.Answers)) },
		"codethird":   func(*testing.T) string { return thousands(int64(code.Third)) },
		"coderight":   func(*testing.T) string { return thousands(int64(code.Right)) },
		"codebreaks":  func(*testing.T) string { return thousands(int64(breaks)) },
		"codehidden":  func(*testing.T) string { return thousands(int64(code.Answers - code.Right - breaks)) },
		"ownruns":     owned("agent-sessions"),
		"ownplaces":   owned("agent-rewrite-codemod", "agent-rewrite-comby"),
		"wrongruns":   wrongRuns, "strictruns": strictRuns,
		"read":  func(*testing.T) string { return thousands(int64(read)) },
		"right": func(*testing.T) string { return thousands(int64(right)) },
		"known": known, "misjudged": misjudged("joined"),
		"looked": mistaken(true), "unlooked": mistaken(false), "restored": restored,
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
		fmt.Sprintf("%d of %d answers are wrong, all for `%s`", len(wrong), len(paste.Answers)+len(repo.Answers), strings.Join(slices.Compact(wrong), "`, `")),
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
	} {
		if !strings.Contains(text(t, decided), want) {
			t.Errorf("the page has to say %q", want)
		}
	}
}

func restored(t *testing.T) string {
	t.Helper()
	var recording struct {
		Sessions []struct {
			LinesAdded   int `json:"lines_added"`
			LinesRemoved int `json:"lines_removed"`
		}
	}
	load(t, "cases/work-difftastic-repo/"+session.RecordingFile, &recording)
	n := 0
	for _, one := range recording.Sessions {
		if one.LinesAdded+one.LinesRemoved > 0 {
			n++
		}
	}
	return fmt.Sprintf("%d of the %d", n, len(recording.Sessions))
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

func TestTheReplacedReadingsOfTheCodeAreCounted(t *testing.T) {
	const job = "minify-repo-commander"
	said := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/esbuild-repo-passed.tsv")), "\n")[1:] {
		parts := strings.Split(line, "\t")
		if said[parts[1]] = append(said[parts[1]], parts[3]); parts[0] != job {
			t.Errorf("an old reading is about %s", parts[0])
		}
	}
	asked, err := wording.Load(filepath.Join(root(t), "sessions/reading/tasks"))
	if err != nil {
		t.Fatal(err)
	}
	known, retired, both, apart := 0, 0, 0, 0
	for _, folder := range []string{"3", "4"} {
		set, err := outside.Load(filepath.Join(root(t), "sessions/held-out/esbuild", folder))
		if err != nil {
			t.Fatal(err)
		}
		whole, err := set.Jobs[job].Finished()
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range whole.Answer {
			i := slices.IndexFunc(asked[job], func(r wording.Request) bool { return r.ID == one.Request })
			old := said[blind.ID(job, asked[job][i].Text, one.Text)]
			if len(old) != 2 {
				t.Errorf("%s has %d old readings", one.ID, len(old))
				continue
			}
			known++
			switch {
			case one.Retired == "":
			case old[0] == "wrong" && old[1] == "wrong":
				both++
				retired++
			case old[0] != old[1]:
				apart++
				retired++
			}
		}
	}
	differ := 0
	for _, old := range said {
		if len(old) != 2 || old[0] != old[1] {
			differ++
		}
	}
	if len(said) != 39 || known != 9 || retired != 3 || both != 2 || apart != 1 || differ != 8 {
		t.Errorf("%d changes with %d known ones, %d of them retired: both readers call %d wrong and differ about %d; they differ about %d in all", len(said), known, retired, both, apart, differ)
	}
	page := text(t, decided)
	for _, want := range []string{
		"Two readers had judged all 39 changes of this job, 30 recorded ones and nine that we know.",
		"Both readers called two of these three wrong",
		"About the third one they differed, and also about seven recorded changes.",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has to say %q", want)
		}
	}
}

func TestTheSecondReadingOfOneCodeJobIsCounted(t *testing.T) {
	const job = "minify-repo-commander"
	old := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/esbuild-repo-passed.tsv")), "\n")[1:] {
		parts := strings.Split(line, "\t")
		old[parts[1]] = append(old[parts[1]], parts[3])
	}
	known, err := blind.LoadReadings(filepath.Join(root(t), "sessions/readings/tests/passed.json"))
	if err != nil {
		t.Fatal(err)
	}
	third, changes := map[string]bool{}, map[string]bool{}
	wrong, both, apart, recorded, ours := 0, 0, 0, 0, 0
	for i, said := range []blind.Readings{readingsOf(t, "esbuild-repo-passed"), known} {
		for _, one := range said.Answers {
			if one.Task != job {
				continue
			}
			changes[one.ID] = true
			if len(one.Readings) > 2 {
				third[one.ID] = true
			}
			if i == 1 {
				ours++
				continue
			}
			recorded++
			if !one.Right {
				wrong++
			}
			switch before := old[one.ID]; {
			case len(before) != 2:
				t.Errorf("%s has %d old readings", one.ID, len(before))
			case before[0] != before[1]:
				apart++
			case before[0] == "wrong":
				both++
			}
		}
	}
	word := func(n int) string {
		if words := strings.Fields("none one two three four five six seven eight nine"); n < len(words) {
			return words[n]
		}
		return strconv.Itoa(n)
	}
	want := fmt.Sprintf("The two new readers differ about %s of the %d changes. The joined verdict is the known one for all %s that we know. Of the %d recorded changes, %s are wrong now. The first two readers had both called %s of them wrong, and they had differed about %s.",
		word(len(third)), len(changes), word(ours), recorded, word(wrong), word(both), word(apart))
	if !strings.Contains(text(t, decided), want) {
		t.Errorf("the page has to say %q", want)
	}
}

func brokenTests(t *testing.T) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/tests/own-tests.tsv")), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) < 3 {
			t.Fatalf("%q is no row", line)
		}
		number, err := strconv.Atoi(row[2])
		if _, twice := out[row[1]]; err != nil || twice || (number > 0) != (len(row) == 4) {
			t.Fatalf("%q: %v", line, err)
		}
		out[row[1]] = number
	}
	return out
}

// TestNoChangeThatTheReadersCallRightBreaksATestOfItsProject compares the readers with a measure that does not come from them.
func TestNoChangeThatTheReadersCallRightBreaksATestOfItsProject(t *testing.T) {
	known, err := blind.LoadReadings(filepath.Join(root(t), "sessions/readings/tests/passed.json"))
	if err != nil {
		t.Fatal(err)
	}
	broken, seen := brokenTests(t), map[string]bool{}
	for _, one := range slices.Concat(readingsOf(t, "esbuild-repo-passed").Answers, known.Answers) {
		number, run := broken[one.ID]
		if seen[one.ID] = true; !run || one.Right && number > 0 {
			t.Errorf("%s of %s: run %t, right %t, %d tests fail", one.ID, one.Task, run, one.Right, number)
		}
	}
	if len(seen) != len(broken) {
		t.Errorf("the list has %d changes, and the readers judged %d", len(broken), len(seen))
	}
}

var tooStrict = []struct {
	job, check string
	asked      []string
}{
	{"fix-nodemailer", "name with two commas", []string{"address-book", "every-comma"}},
	{"fix-goldmark", "address in angle brackets", []string{"readers"}},
}

func strict(t *testing.T) (table string, wrong, only int) {
	t.Helper()
	count := make([]int, len(tooStrict))
	for _, was := range publishedFirst(t) {
		if was.right {
			continue
		}
		wrong++
		for i, one := range tooStrict {
			if len(was.failed) == 1 && was.job == one.job && was.failed[0] == one.check && !slices.Contains(one.asked, was.request) {
				count[i]++
			}
		}
	}
	lines := []string{"| Job | What the check tries | Requests that ask for it | Sessions with another request that failed only there |", "|---|---|---|---|"}
	for i, one := range tooStrict {
		only += count[i]
		lines = append(lines, fmt.Sprintf("| `%s` | %s | `%s` | %d |", one.job, one.check, strings.Join(one.asked, "`, `"), count[i]))
	}
	return strings.Join(lines, "\n"), wrong, only
}

func strictTable(t *testing.T) string {
	t.Helper()
	table, _, _ := strict(t)
	return table
}

func wrongRuns(t *testing.T) string {
	t.Helper()
	_, wrong, _ := strict(t)
	return thousands(int64(wrong))
}

func strictRuns(t *testing.T) string {
	t.Helper()
	_, _, only := strict(t)
	return thousands(int64(only))
}

func owned(names ...string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		ran := 0
		for _, name := range names {
			ran += ownTests(t, name)
		}
		return thousands(int64(ran))
	}
}

// brokenForGood has the jobs whose failed test of the library is no luck: it passed 40 of 40 times over our solution and
// failed 40 of 40 times over each recorded change.
var brokenForGood = map[string][]string{againTest: {"fix-mergo"}}

func ownTests(t *testing.T, name string) (ran int) {
	t.Helper()
	var is struct{ Sessions []session.Row }
	load(t, "cases/"+name+"/"+session.RecordingFile, &is)
	for _, row := range is.Sessions {
		for _, v := range row.Checks {
			if v.Name != "own tests" {
				continue
			}
			if ran++; !v.Passed && !slices.Contains(brokenForGood[name], row.Task) {
				t.Errorf("%s: a session of %s failed a test of the library; run that test 40 times over our solution, as docs/EVALS-AUDIT.md says", name, row.Task)
			}
		}
	}
	return ran
}

// TestNoPublishedVerdictComesFromATestOfALibrary finds a session that may be called wrong because a test failed by luck.
func TestNoPublishedVerdictComesFromATestOfALibrary(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root(t), "cases/*", session.RecordingFile))
	if err != nil {
		t.Fatal(err)
	}
	ran := 0
	for _, file := range files {
		ran += ownTests(t, filepath.Base(filepath.Dir(file)))
	}
	if ran == 0 {
		t.Error("no session ran the tests of its library")
	}
}

func TestTheCloseCaseOfTheCodeIsCounted(t *testing.T) {
	close := 0
	for _, one := range readingsOf(t, "esbuild-repo-passed").Answers {
		if one.Task != "minify-repo-semver" || len(one.Readings) < 3 {
			continue
		}
		first, second, third := one.Readings[0], one.Readings[1], one.Readings[2]
		if first.Right || !second.Right || third.Right || !strings.Contains(first.Reason, "tap-snapshots") || strings.Contains(second.Reason, "test") || !strings.Contains(third.Reason, "snapshot") {
			t.Errorf("%s is another case", one.ID)
		}
		close++
	}
	if want := "**Four changes of `semver` are a close case.**"; close != 4 || !strings.Contains(text(t, decided), want) {
		t.Errorf("%d changes, and the page has to say %q", close, want)
	}
}

func TestTheReplacedReadingsOfAnUnclearJobAreCounted(t *testing.T) {
	const job, before, now = "go-ioutil", "Before, all five recorded changes were wrong.", "All five are right now."
	old, was := map[string]bool{}, 0
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/codemod.tsv")), "\n")[1:] {
		parts := strings.Split(line, "\t")
		if old[parts[1]] = true; parts[0] != job || parts[3] != "wrong" {
			t.Errorf("an old reading of %s says %s", parts[0], parts[3])
		}
		was++
	}
	right := 0
	for _, one := range readingsOf(t, "codemod").Answers {
		if one.Task != job {
			continue
		}
		if !old[one.ID] {
			t.Errorf("%s has no old reading", one.ID)
		}
		if one.Right {
			right++
		}
	}
	known, err := blind.LoadReadings(filepath.Join(root(t), "sessions/readings/tests/rewrite.json"))
	if err != nil {
		t.Fatal(err)
	}
	still := 0
	for _, one := range known.Answers {
		if one.Task == job && old[one.ID] && !one.Right {
			still++
		}
	}
	again := 0
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/comby.tsv")), "\n")[1:] {
		parts := strings.Split(line, "\t")
		i := slices.IndexFunc(readingsOf(t, "comby").Answers, func(one blind.Decision) bool { return one.ID == parts[1] })
		if parts[0] != job || parts[3] != "wrong" || i < 0 || !readingsOf(t, "comby").Answers[i].Right {
			t.Errorf("comby: the change %s of %s was %s, and it has to be right now", parts[1], parts[0], parts[3])
		}
		if !old[parts[1]] {
			again++
		}
	}
	if again != 2*2 || !strings.Contains(text(t, decided), "So are the two others of comby.") {
		t.Errorf("comby has %d old readings of changes that codemod does not have", again)
	}
	page := text(t, decided)
	if right != 5 || still != 1 || len(old) != right+still || was != 2*len(old) || !strings.Contains(page, before) || !strings.Contains(page, now) {
		t.Errorf("%d old readings of %d changes, %d recorded ones are right now and %d known ones are still wrong, and the page has to say %q and %q", was, len(old), right, still, before, now)
	}
}

func inTwoWays(t *testing.T) (requests, jobs map[string]bool) {
	t.Helper()
	requests, jobs = map[string]bool{}, map[string]bool{}
	for line := range strings.Lines(text(t, twoWays)) {
		cells := strings.Split(line, "|")
		if len(cells) != 6 || !strings.HasPrefix(cells[1], " `") {
			continue
		}
		job := strings.Trim(cells[1], " `")
		for _, id := range strings.FieldsFunc(strings.ReplaceAll(cells[2], " and ", ","), func(r rune) bool { return strings.ContainsRune(" ,`", r) }) {
			if requests[job+" "+id] {
				t.Errorf("request %s of %s is there twice", id, job)
			}
			requests[job+" "+id], jobs[job] = true, true
		}
	}
	return requests, jobs
}

func TestEveryRequestThatReadsInTwoWaysExists(t *testing.T) {
	byFolder, _ := everyRequest(t)
	known := map[string]bool{}
	for _, jobs := range byFolder {
		for job, asked := range jobs {
			for _, one := range asked {
				known[job+" "+one.ID] = true
			}
		}
	}
	requests, _ := inTwoWays(t)
	for _, name := range slices.Sorted(maps.Keys(requests)) {
		if !known[name] {
			t.Errorf("no request is called %q", name)
		}
	}
	if len(requests) == 0 {
		t.Error("the page names no request")
	}
}

func TestTheReplacedReadingsOfTheReportAreCounted(t *testing.T) {
	jobs, before, right, wrong := map[string]bool{}, map[string]bool{}, map[string]int{}, map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/toon-more.tsv")), "\n")[1:] {
		parts := strings.Split(line, "\t")
		jobs[parts[0]], before[parts[1]] = true, true
		if parts[3] == "right" {
			right[parts[2]]++
		} else {
			wrong[parts[2]]++
		}
	}
	again, both := 0, 0
	for _, one := range readingsOf(t, "toon-more").Answers {
		if before[one.ID] {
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

func TestTheNewWrongChangesAreCounted(t *testing.T) {
	set, err := outside.Load(filepath.Join(root(t), "sessions/held-out/esbuild/4"))
	if err != nil {
		t.Fatal(err)
	}
	count := set.Count(set.Judged[0])
	wrong := count[outside.Wrong+" "+outside.Changed]
	if right := count[outside.Right+" "+outside.Changed]; len(set.Judged) != 1 || right.All != 0 || wrong.All != 3*len(set.Jobs) {
		t.Errorf("set 4 has %d rounds, %d right and %d wrong changes for %d jobs", len(set.Judged), right.All, wrong.All, len(set.Jobs))
	}
	page := text(t, audited)
	for _, want := range []string{
		fmt.Sprintf("Set 4 of esbuild has %d new ones, three for each of the seven jobs.", wrong.All),
		fmt.Sprintf("The repaired checks accept [%d of the %d]", wrong.Misjudged, wrong.All),
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has to say %q", want)
		}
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

type firstReading struct {
	right map[string]bool
	third int
	wrong map[string]int
}

func firstReadings(t *testing.T, file string) firstReading {
	t.Helper()
	out, said := firstReading{right: map[string]bool{}, wrong: map[string]int{}}, map[string]map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/"+file+".tsv")), "\n")[1:] {
		parts := strings.Split(line, "\t")
		if said[parts[1]] == nil {
			said[parts[1]] = map[string]bool{}
		}
		said[parts[1]][parts[2]] = parts[3] == "right"
	}
	known := labels(t, coding)
	for id, by := range said {
		out.right[id] = by[blind.First]
		if last, ok := by[blind.Third]; ok {
			out.right[id] = last
			out.third++
		}
		for reader, right := range by {
			if label, ok := known[id]; ok && label.Right != right {
				out.wrong[reader]++
			}
		}
		if label, ok := known[id]; ok && label.Right != out.right[id] {
			out.wrong["joined"]++
		}
	}
	return out
}

func rightOnes(of map[string]bool) (n int) {
	for _, right := range of {
		if right {
			n++
		}
	}
	return n
}

func TestTheFirstReadingsOfTheCodingJobsAreCounted(t *testing.T) {
	first, known := firstReadings(t, "agent-sessions-passed-2"), firstReadings(t, "coding-known")
	wrongBefore, before := map[string]bool{}, map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/agent-sessions-passed.tsv")), "\n")[1:] {
		parts := strings.Split(line, "\t")
		right, recorded := first.right[parts[1]]
		if !recorded {
			continue
		}
		before[parts[1]] = true
		switch {
		case parts[3] == "wrong" && right:
			wrongBefore[parts[1]] = true
		case parts[3] == "right" && !right:
			t.Errorf("%s was right before and is wrong now", parts[1])
		}
	}
	page := text(t, decided)
	for _, want := range []string{
		fmt.Sprintf("The readers got %d different recorded changes and called %d of them right. About %d the first two differed.", len(first.right), rightOnes(first.right), first.third),
		fmt.Sprintf("Of the %d changes that we know, the first reader misjudged none and the second one %d. For all %d, [the joined verdict is the known one]", len(known.right), known.wrong[blind.Second], len(known.right)),
		fmt.Sprintf("They are about %d recorded changes. In %d of these a reader had said wrong, and now the change is right. None moved the other way.", len(before), len(wrongBefore)),
	} {
		if known.wrong[blind.First]+known.wrong["joined"] != 0 || !strings.Contains(page, want) {
			t.Errorf("the page has to say %q, and the readers have %v", want, known.wrong)
		}
	}
}

func TestTheLastReadingsOfTheCodingJobsAreCounted(t *testing.T) {
	said, small := readingsOf(t, "agent-sessions-passed"), readingsOf(t, "small-start-passed")
	known, err := blind.LoadReadings(filepath.Join(root(t), "sessions/readings/tests/coding.json"))
	if err != nil {
		t.Fatal(err)
	}
	n, label := against(t, coding, known), labels(t, coding)
	rightMissed, wrongMissed := 0, 0
	for _, one := range known.Answers {
		for _, r := range one.Readings {
			switch {
			case r.Right == label[one.ID].Right:
			case label[one.ID].Right:
				rightMissed++
			default:
				wrongMissed++
			}
		}
	}
	first, now, lost, won, both := firstReadings(t, "agent-sessions-passed-2").right, map[string]bool{}, 0, 0, 0
	for _, one := range said.Answers {
		now[one.ID] = true
		was, read := first[one.ID]
		switch {
		case !read:
			t.Errorf("%s has no first reading", one.ID)
		case was && !one.Right:
			lost++
		case !was && one.Right:
			won++
		}
	}
	for _, one := range small.Answers {
		if now[one.ID] {
			both++
		}
	}
	page := text(t, decided)
	for _, want := range []string{
		fmt.Sprintf("| [agent-sessions](recorded/agent-sessions-passed.json) | %d | %d | %d |", said.Counts.Answers, said.Counts.Right, said.Counts.Third),
		fmt.Sprintf("| [the small start](recorded/small-start-passed.json) | %d | %d | %d |", small.Counts.Answers, small.Counts.Right, small.Counts.Third),
		fmt.Sprintf("Of the %d changes, %d had been right and are wrong now, and %d had been wrong and are right now.", len(said.Answers), lost, won),
		fmt.Sprintf("[All %d](tests/coding.json) lay unmarked in the packs. The first reader misjudged none of them and the second one %d: one right change and four wrong ones.", known.Counts.Answers, n[blind.Second]),
		fmt.Sprintf("the joined verdict is the known one for all %d.", known.Counts.Answers),
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has to say %q", want)
		}
	}
	if both != 4 || rightMissed != 1 || wrongMissed != 4 || n[blind.First]+n["joined"] != 0 {
		t.Errorf("%d changes are in both recordings, the readers missed %d right and %d wrong known ones, and they have %v", both, rightMissed, wrongMissed, n)
	}
}

func TestThePagesSayHowTheCodingChecksJudgeChangesFromOutside(t *testing.T) {
	set, err := outside.Load(filepath.Join(root(t), "sessions/held-out/coding/1"))
	if err != nil {
		t.Fatal(err)
	}
	count := set.Count(set.Judged[len(set.Judged)-1])
	right, wrong := count[outside.Right+" "+outside.Changed], count[outside.Wrong+" "+outside.Changed]
	want := fmt.Sprintf("They let %d of the %d wrong changes pass and refused none of the %d right ones.", wrong.Misjudged, wrong.All, right.All)
	if right.Misjudged != 0 || !strings.Contains(text(t, audited), want) {
		t.Errorf("the page has to say %q, and the checks refused %d right changes", want, right.Misjudged)
	}
}
