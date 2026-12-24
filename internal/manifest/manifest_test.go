package manifest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
		"unknown evidence":            {`evidence = "executed"`, `evidence = "seen"`, "evidence must be"},
		"unknown input":               {`evidence = "executed"`, "evidence = \"executed\"\npath = [\"beta\"]", `unknown input "beta"`},
		"a field is missing":          {`file = "a.txt"`, "", `needs the field "file"`},
		"a field is not a text":       {`file = "a.txt"`, "file = 3", "must be a text"},
		"a hook for the baseline":     {"run = \"cat {file}\"", "run = \"cat {file}\"\nhook = \"rewrite\"", "belongs to a tool"},
		"a kind that is a number":     {`facts = '^(\w+)'`, `facts = { word = 3 }`, "facts.word must be a text"},
		"facts without a kind":        {`facts = '^(\w+)'`, `facts = {}`, "one pattern for each kind"},
		"two groups of facts":         {`facts = '^(\w+)'`, `facts = '(a)(b)'`, "more than one group"},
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
