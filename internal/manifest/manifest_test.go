package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const valid = `
id = "demo"
title = "t"
question = "q"
limits = "l"
expect_items = 1
independent_items = "each is another file"
[harness]
board = "b"
concept = "c"
agent = "none"
model = "none"
tasks = "t"
runs = "r"
isolation = "i"
judge = "j"
quality = "q"
measured_by = "m"
measured_by_kind = "project"
example = "one"
[source]
evidence = "executed"
[inputs.zeta]
kind = "git"
url = "https://example.com/z"
commit = "0123456789012345678901234567890123456789"
[inputs.alpha]
kind = "file"
url = "https://example.com/a"
sha256 = "0123456789012345678901234567890123456789012345678901234567890123"
[[arms]]
name = "raw"
role = "baseline"
run = "cat {file}"
[[arms]]
name = "tool"
role = "candidate"
run = "tool {file} {file}"
[[comparisons]]
arm = "tool"
against = "raw"
thesis = "smaller"
[[metrics]]
name = "tokens"
[[metrics]]
name = "tokens_cl100k"
[[items]]
id = "one"
file = "a.txt"
sort_lines = true
facts = '^(\w+)'
`

func load(t *testing.T, text string) (Case, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "case.toml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(dir)
}

func TestAValidCaseIsReadCompletely(t *testing.T) {
	c, err := load(t, valid)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(c.Inputs.Keys(), " "); got != "zeta alpha" {
		t.Errorf("the inputs lost the order of the file: %s", got)
	}
	run, _ := c.Commands(c.Items[0]).Get("tool")
	if run != "tool a.txt a.txt" || !c.Items[0].SortLines || c.Items[0].Facts == nil || c.Baseline() != "raw" {
		t.Errorf("got %q and %+v", run, c.Items[0])
	}
}

func TestAnAmbiguousCaseIsRefused(t *testing.T) {
	for name, c := range map[string]struct{ old, new, want string }{
		"another id":                  {`id = "demo"`, `id = "other"`, "folder name"},
		"no question":                 {`question = "q"`, `question = ""`, `missing "question"`},
		"a short name that is long":   {`title = "t"`, "title = \"t\"\nshort = \"" + strings.Repeat("x", 41) + "\"", "at most 40 characters"},
		"a note that is long":         {`title = "t"`, "title = \"t\"\nnote = \"" + strings.Repeat("x", 91) + "\"", "at most 90 characters"},
		"unknown key":                 {`title = "t"`, "title = \"t\"\ntittle = \"t\"", `unknown key "tittle"`},
		"unknown key in an arm":       {`role = "candidate"`, "role = \"candidate\"\nrune = \"x\"", "unknown key"},
		"unknown key in the source":   {`evidence = "executed"`, "evidence = \"executed\"\nrequires = [\"jq\"]", "unknown key"},
		"harness without a judge":     {`judge = "j"`, "", `needs "judge"`},
		"harness without its maker":   {"measured_by_kind = \"project\"\n", "", `needs "measured_by_kind"`},
		"sessions from nowhere":       {`example = "one"`, "example = \"one\"\nsessions = 3", "go together"},
		"a maker we do not test":      {`"project"`, `"outsider"`, "measured_by_kind is one of"},
		"a field without sessions":    {`name = "tokens"`, "name = \"tokens\"\nfield = \"f\"", "only such a list has fields"},
		"a list without sides":        {`evidence = "executed"`, "evidence = \"recorded\"\nfile = \"s.json\"", "needs id_field and arm_field"},
		"an unknown maker":            {`"project"`, `"friend"`, "measured_by_kind is one of"},
		"empty harness field":         {`judge = "j"`, `judge = " "`, "empty field"},
		"a branch is not a pin":       {`commit = "0123456789012345678901234567890123456789"`, `commit = "main"`, "pin a full commit"},
		"a loose download":            {`sha256 = "0123456789012345678901234567890123456789012345678901234567890123"`, "", "needs a sha256"},
		"an input with a dash":        {"[inputs.alpha]", "[inputs.al-pha]", "becomes a variable"},
		"two baselines":               {`role = "candidate"`, `role = "baseline"`, "2 baseline arms"},
		"a sentence in no recording":  {`run = "tool {file} {file}"`, "run = \"tool {file} {file}\"\nsentence = \"Be short.\"", "a sentence for the instructions is a control of a recording"},
		"a wish without a recording":  {`role = "candidate"`, "role = \"candidate\"\nasks = \"Be short.\"", "only the tool or the plain way of a recording"},
		"somebody else who waits":     {`role = "candidate"`, "role = \"candidate\"\nwaits = \"person\"", "only a way of ours waits"},
		"waiting for anything":        {`role = "candidate"`, "role = \"candidate\"\ntool = {name = \"tool\", version = \"1\", input = \"alpha\"}\nours = true\nwaits = \"better numbers\"", "only a way of ours waits"},
		"a plain way as a candidate":  {`run = "tool {file} {file}"`, "run = \"tool {file} {file}\"\nplain = \"cat -s\"", "a plain way is a control"},
		"unknown role":                {`role = "candidate"`, `role = "best"`, "unknown arm role"},
		"the same arm twice":          {`name = "tool"`, `name = "raw"`, "unique"},
		"unknown arm":                 {`arm = "tool"`, `arm = "tol"`, "unknown arm"},
		"more uses than runs":         {`role = "candidate"`, "role = \"candidate\"\ntool_runs = {used = 3, of = 2, where = \"w\"}", "tool_runs belongs"},
		"uses from nowhere":           {`role = "candidate"`, "role = \"candidate\"\ntool_runs = {used = 1, of = 2}", "tool_runs belongs"},
		"a reference is no tool":      {`role = "baseline"`, "role = \"baseline\"\ntool_runs = {used = 1, of = 2, where = \"w\"}", "tool_runs belongs"},
		"no thesis":                   {`thesis = "smaller"`, "", "say the thesis"},
		"a claim from nowhere":        {`[[items]]`, "[[claims]]\narm = \"tool\"\nagainst = \"raw\"\nmetric = \"tokens\"\n[[items]]", "where it was published"},
		"one token counter":           {"[[metrics]]\nname = \"tokens_cl100k\"\n", "", "also needs the metric tokens_cl100k"},
		"items without a family":      {"independent_items = \"each is another file\"\n", "", "no item has a family"},
		"a family and a promise":      {"file = \"a.txt\"", "file = \"a.txt\"\nfamily = \"f\"", "cannot be true as well"},
		"unknown metric":              {`name = "tokens"`, `name = "tokns"`, "not built in"},
		"unknown direction":           {`name = "tokens"`, "name = \"tokens\"\nbetter = \"more\"", "lower or higher"},
		"a yes or no without a field": {`name = "tokens"`, "name = \"tokens\"\nyes_no = true", "yes or no"},
		"a change that hides much":    {`expect_items = 1`, "expect_items = 1\nsmallest_change = 0.06", "a share from 0 to 0.05"},
		"a change below nothing":      {`expect_items = 1`, "expect_items = 1\nsmallest_change = -0.01", "a share from 0 to 0.05"},
		"no question at the start":    {`name = "tokens"`, "name = \"tokens\"\nquestion = false", "always a question"},
		"a number only shown":         {`name = "tokens_cl100k"`, "name = \"tokens_cl100k\"\nquestion = false", "only a recording with a run_field"},
		"a first part of nothing":     {`evidence = "executed"`, "evidence = \"recorded\"\nfile = \"s.json\"\nid_field = \"t\"\narm_field = \"s\"\nfirst_part = true", "has a first part"},
		"unknown evidence":            {`evidence = "executed"`, `evidence = "seen"`, "evidence must be"},
		"unknown input":               {`evidence = "executed"`, "evidence = \"executed\"\npath = [\"beta\"]", `unknown input "beta"`},
		"a field is missing":          {`file = "a.txt"`, "", `needs the field "file"`},
		"a field is not a text":       {`file = "a.txt"`, "file = 3", "must be a text"},
		"a hook for the baseline":     {"run = \"cat {file}\"", "run = \"cat {file}\"\nhook = \"rewrite\"", "belongs to a tool"},
		"a kind that is a number":     {`facts = '^(\w+)'`, `facts = { word = 3 }`, "facts.word must be a text"},
		"facts without a kind":        {`facts = '^(\w+)'`, `facts = {}`, "one pattern for each kind"},
		"two groups of facts":         {`facts = '^(\w+)'`, `facts = '(a)(b)'`, "more than one group"},
		"a made input with a url":     {"[[arms]]", "[inputs.graph]\nkind = \"made\"\nfrom = [\"alpha\"]\nrun = \"x\"\nurl = \"u\"\n[[arms]]", "needs from and run, and only them"},
		"made from nothing":           {"[[arms]]", "[inputs.graph]\nkind = \"made\"\nrun = \"x\"\n[[arms]]", "needs from and run"},
		"made without a command":      {"[[arms]]", "[inputs.graph]\nkind = \"made\"\nfrom = [\"alpha\"]\n[[arms]]", "needs from and run"},
		"made from an input below":    {"[inputs.zeta]", "[inputs.graph]\nkind = \"made\"\nfrom = [\"zeta\"]\nrun = \"x\"\n[inputs.zeta]", "not an input above it"},
		"a download with a command":   {"[inputs.alpha]\nkind = \"file\"", "[inputs.alpha]\nkind = \"file\"\nrun = \"x\"", "only an input of the kind made"},
	} {
		t.Run(name, func(t *testing.T) {
			if strings.Count(valid, c.old) == 0 {
				t.Fatalf("%q is not in the valid case", c.old)
			}
			_, err := load(t, strings.Replace(valid, c.old, c.new, 1))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want %q", err, c.want)
			}
		})
	}
}

func TestAListOfSessionsNeedsAFieldForEachMetric(t *testing.T) {
	list := strings.NewReplacer(`evidence = "executed"`, "evidence = \"recorded\"\nfile = \"s.json\"\nid_field = \"id\"\narm_field = \"arm\"",
		`name = "tokens"`, "name = \"tokens\"\nfield = \"t\"", `name = "tokens_cl100k"`, "name = \"tokens_cl100k\"\nfield = \"c\"").Replace(valid)
	list, _, _ = strings.Cut(list, "[[items]]")
	if _, err := load(t, list); err != nil {
		t.Fatalf("a complete list was refused: %v", err)
	}
	_, err := load(t, strings.Replace(list, "field = \"t\"\n", "", 1))
	if err == nil || !strings.Contains(err.Error(), `"tokens": a list of sessions needs a field for each metric`) {
		t.Errorf("a metric without a field: got %v", err)
	}
	for metric, refused := range map[string]bool{
		"name = \"tests that pass in percent\"\nfield = \"pass_pct\"": false,
		"name = \"tests that pass\"\nfield = \"pass_pct\"":            true,
		"name = \"tests that pass in percent\"\nfield = \"pass\"":     true,
	} {
		_, err := load(t, list+"[[metrics]]\n"+metric+"\n")
		if (err != nil) != refused || refused && !strings.Contains(err.Error(), "a share has a field that ends with _pct and a name that ends with") {
			t.Errorf("%s: got %v", metric, err)
		}
	}
}

func TestARecordingAsksTenQuestionsAtMost(t *testing.T) {
	list := strings.NewReplacer(`evidence = "executed"`, "evidence = \"recorded\"\nfile = \"s.json\"\nid_field = \"id\"\narm_field = \"arm\"\nrun_field = \"run\"",
		`name = "tokens"`, "name = \"tokens\"\nfield = \"t\"", `name = "tokens_cl100k"`, "name = \"tokens_cl100k\"\nfield = \"c\"").Replace(valid)
	list, _, _ = strings.Cut(list, "[[items]]")
	more := func(n int, mark string) string {
		var out strings.Builder
		for i := range n {
			fmt.Fprintf(&out, "[[metrics]]\nname = \"%s%d\"\nfield = \"f\"\n%s", strings.TrimSpace(mark), i, mark)
		}
		return out.String()
	}
	const shown = "question = false\n"
	for name, c := range map[string]struct {
		text    string
		refused bool
	}{
		"ten questions":                           {list + more(8, ""), false},
		"ten questions and five that are shown":   {list + more(8, "") + more(5, shown), false},
		"eleven questions":                        {list + more(9, ""), true},
		"eleven, and they are no runs in pairs":   {strings.Replace(list, "run_field = \"run\"\n", "", 1) + more(9, ""), false},
		"eleven, and one more that is only shown": {list + more(9, "") + more(1, shown), true},
	} {
		_, err := load(t, c.text)
		if refused := err != nil; refused != c.refused || refused && !strings.Contains(err.Error(), "asks 10 questions at most and this one asks 11") {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestOnlyTheRecordingsWhoseResultsWereSeenAskMore(t *testing.T) {
	seen := map[string]bool{}
	for _, pattern := range []string{"../../cases/*/case.toml", "../../sessions/*case.toml", "../../sessions/*/case.toml", "../../sessions/*/cases/*.toml"} {
		files, err := filepath.Glob(pattern)
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: %d files, %v", pattern, len(files), err)
		}
		for _, name := range files {
			var f file
			if _, err := toml.DecodeFile(name, &f); err != nil {
				t.Fatal(err)
			}
			asked := 0
			for _, m := range f.Metrics {
				if result.Metric(m).Asked() {
					asked++
				}
			}
			if f.Source.RunField == "" || asked <= mostQuestions {
				continue
			}
			seen[f.ID] = true
			if !slices.Contains(askedMore, f.ID) {
				t.Errorf("%s asks %d questions, and a recording may ask %d", name, asked, mostQuestions)
			}
		}
	}
	for _, id := range askedMore {
		if !seen[id] {
			t.Errorf("%s is named as an exception and does not need it", id)
		}
	}
}

func TestIndependenceFollowsFromWhoMeasured(t *testing.T) {
	for kind, want := range map[string]bool{"project": false, "this-bench": true} {
		c, err := load(t, strings.Replace(valid, `"project"`, `"`+kind+`"`, 1))
		if err != nil || c.Harness.Independent != want {
			t.Errorf("%s: got %v, %v", kind, c.Harness.Independent, err)
		}
	}
}

func TestTheKindsOfFactsKeepTheirOrder(t *testing.T) {
	c, err := load(t, strings.Replace(valid, `facts = '^(\w+)'`, "facts = { zone = '(z)', all = 'a' }\n[[items]]\nid = \"two\"\nfile = \"b.txt\"\nfacts = { place = '(p)', error = 'e' }", 1))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, item := range c.Items {
		for _, kind := range item.Facts {
			got = append(got, item.ID+"."+kind.Name)
		}
	}
	if text := strings.Join(got, " "); text != "one.zone one.all two.place two.error" {
		t.Errorf("got %s", text)
	}
}

func TestEveryPublishedCaseIsValid(t *testing.T) {
	files, _ := filepath.Glob("../../cases/*/case.toml")
	if len(files) == 0 {
		t.Fatal("no case found")
	}
	for _, file := range files {
		if _, err := Load(filepath.Dir(file)); err != nil {
			t.Error(err)
		}
	}
}

func TestACaseCanBeDeclaredBeforeItsFirstRun(t *testing.T) {
	for line, want := range map[string]bool{"expect_items = 1": false, "expect_items = 1\ndraft = true": true} {
		c, err := load(t, strings.Replace(valid, "expect_items = 1", line, 1))
		if err != nil || c.Draft != want {
			t.Errorf("%q: got %v and %v, want %v", line, c.Draft, err, want)
		}
	}
}

func TestACaseMayNameTheSmallestChangeThatCounts(t *testing.T) {
	for line, want := range map[string]float64{"expect_items = 1": SmallestChange, "expect_items = 1\nsmallest_change = 0": 0, "expect_items = 1\nsmallest_change = 0.05": 0.05} {
		c, err := load(t, strings.Replace(valid, "expect_items = 1", line, 1))
		if err != nil || c.SmallestChange != want {
			t.Errorf("%q: got %v and %v, want %v", line, c.SmallestChange, err, want)
		}
	}
}

func TestTheCasesWhoseResultsWereSeenCountEveryChange(t *testing.T) {
	for _, id := range []string{"ast-grep-outline", "calibration", "difftastic-diff", "esbuild-minify", "html-to-markdown", "rtk-commands", "rtk-promises", "rtk-scale", "rtk-test-output", "toon-json", "yek-packer"} {
		c, err := Load(filepath.Join("../../cases", id))
		if err != nil || c.SmallestChange != 0 {
			t.Errorf("%s was published before the rule of 2026-12-24 and has to count every change: got %v, %v", id, c.SmallestChange, err)
		}
	}
}

func TestMainQuestionsShareOneSideAndLeaveOthers(t *testing.T) {
	arm := func(name string) string {
		return "[[arms]]\nname = \"" + name + "\"\nrole = \"control\"\nrun = \"cat {file}\"\n"
	}
	ask := func(name, against, mark string) string {
		return "[[comparisons]]\narm = \"" + name + "\"\nagainst = \"" + against + "\"\nthesis = \"t\"\n" + mark
	}
	const main, start = "main = true\n", "[[comparisons]]\narm = \"tool\"\nagainst = \"raw\"\nthesis = \"smaller\"\n"
	for name, c := range map[string]struct{ questions, want string }{
		"two main and one other": {ask("tool", "raw", main) + ask("b", "raw", main) + ask("tool", "b", ""), ""},
		"two reference sides":    {ask("tool", "raw", main) + ask("tool", "b", main) + ask("b", "raw", ""), "asked against the same side, here raw"},
		"all of them":            {ask("tool", "raw", main) + ask("b", "raw", main), "every comparison is marked as main"},
	} {
		text := strings.Replace(valid, start, arm("b")+c.questions, 1)
		got, err := load(t, text)
		if c.want == "" && (err != nil || !got.Comparisons[0].Main || got.Comparisons[2].Main) {
			t.Errorf("%s: got %v and %+v", name, err, got.Comparisons)
		}
		if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}
