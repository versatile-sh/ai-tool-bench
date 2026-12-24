package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/audit"
)

const (
	result = "results/calibration.json"
	text   = "results/evidence/calibration/oc_pods.jq-compact.txt"
)

func copyOf(t *testing.T, folders ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, folder := range folders {
		if err := os.CopyFS(filepath.Join(root, folder), os.DirFS(filepath.Join("..", folder))); err != nil {
			t.Fatal(err)
		}
	}
	files := []string{"README.md"}
	for _, folder := range folders {
		if id, ok := strings.CutPrefix(folder, "cases/"); ok {
			files = append(files, "results/"+id+".json", "results/"+id+".md")
		}
	}
	for _, file := range files {
		content, err := os.ReadFile(filepath.Join("..", file))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, file), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func replaceOnce(t *testing.T, path, old, changed string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(content, []byte(old)) {
		t.Fatalf("%s does not contain %q", path, old)
	}
	if err := os.WriteFile(path, bytes.Replace(content, []byte(old), []byte(changed), 1), 0o644); err != nil {
		t.Fatal(err)
	}
}

var loadOnce = sync.OnceValues(func() (audit.Counters, error) { return audit.LoadCounters(context.Background(), ".cache") })

func load(context.Context, string) (audit.Counters, error) { return loadOnce() }

func run(root string) (int, string) {
	var out, problems bytes.Buffer
	code := recount(context.Background(), []string{root}, load, &out, &problems)
	return code, out.String() + problems.String()
}

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join("testdata", "bench"))); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestUntouchedFixtureMatches(t *testing.T) {
	if code, out := run(fixture(t)); code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}

func TestOneChangeInTheFixtureIsFound(t *testing.T) {
	t.Parallel()
	const (
		counts       = "results/counts.json"
		families     = "results/families.json"
		index        = "results/index.json"
		best         = "results/best.json"
		sessions     = "results/sessions.json"
		familiesCase = "cases/families/case.toml"
		evidence     = "results/evidence/families/"
		readme       = "README.md"
	)
	for name, change := range map[string]struct{ file, old, changed, found string }{
		"a total":                        {counts, `"candidate_total": `, `"candidate_total": 1`, "candidate_total: published 1"},
		"a text":                         {evidence + "log-1.short.txt", "mod", "mud", "sha256"},
		"a fact that is no longer there": {families, `"lossy": 2`, `"lossy": 3`, "facts > lossy: published 3, recounted 2"},
		"an exhibit":                     {evidence + "exhibit-1.txt", "example", "Example", "exhibits"},
		"an interval":                    {families, "-80.8", "-83.8", "ci95_pct: published -83.8"},
		"a random-sign result":           {families, `"flip_test_p": 0.0005`, `"flip_test_p": 0.005`, "flip_test_p: published 0.005"},
		"a stress label":                 {families, `"robust": true`, `"robust": false`, "robust: published false, recounted true"},
		"a family that is split":         {familiesCase, `family = "search"`, `family = "other"`, "sign_test_p"},
		"a verdict":                      {counts, `"verdict": "improves"`, `"verdict": "no change"`, `verdict: published "no change", recounted "improves"`},
		"a verdict on few families":      {families, `"too few to tell"`, `"improves"`, `published "improves", recounted "too few to tell"`},
		"a state":                        {counts, `"saves-quality-held"`, `"saves-quality-lost"`, `state: published "saves-quality-lost"`},
		"a Wilson interval":              {counts, "80.5", "81.5", "ci95_pct"},
		"a Newcombe interval":            {counts, "-6.4", "-5.4", "ci95_points"},
		"a sentence on the page":         {"results/counts.md", "shorter text in most examples, and quality held", "shorter text, but quality is not proven", "results/counts.md, tool vs plain"},
		"the word alone":                 {counts, `"alone": "improves"`, `"alone": "not proven"`, `alone: published "not proven", recounted "improves"`},
		"the other counter":              {counts, `"other_counter": "improves"`, `"other_counter": "worsens"`, "other_counter"},
		"the number of questions":        {families, `"questions": 4`, `"questions": 2`, "questions: published 2, recounted 4"},
		"the independent values":         {families, `"independent": 12`, `"independent": 14`, "independent: published 14, recounted 12"},
		"a session of the source":        {"cases/sessions/sessions.json", `"cost": `, `"cost": 9`, "items > job-1"},
		"a score of the source":          {"cases/sessions/sessions.json", `"ok": true`, `"ok": false`, "passed"},
		"a family in the source":         {"cases/sessions/sessions.json", `"data": "set-2"`, `"data": "set-1"`, "independent: published"},
		"an item left out":               {"results/sessions.json", `"id": "job-8"`, `"id": "job-88"`, `the source has "job-8" and the result has not`},
		"the facts that both show":       {families, `"short vs raw": `, `"short vs raw": 9`, "facts_shared"},
		"what one right result takes":    {sessions, `"verdict": "less per right result"`, `"verdict": "not proven"`, "per_right_result > cost > verdict"},
		"a mean of the runs":             {sessions, `"before": 516.6666666666666`, `"before": 516.6667`, "means > cost > before: published 516.6667, recounted 516.66666666666"},
		"a number without whole jobs":    {"cases/sessions/case.toml", `"Whole jobs"`, `"Fixture"`, "only a whole job with a check of its runs has this number"},
		"the sum of one kind":            {families, `"facts_wanted": 6`, `"facts_wanted": 7`, "facts_by_kind > file > facts_wanted: published 7, recounted 6"},
		"the words of a verdict":         {counts, `"says": "shorter text"`, `"says": "fewer tokens"`, `says: published "fewer tokens", recounted "shorter text"`},
		"a claim where none is made":     {"results/shares.json", `"no-saving-claimed"`, `"saves-quality-not-measured"`, `state: published "saves-quality-not-measured", recounted "no-saving-claimed"`},
		"a run with the tool":            {"results/shares.json", `"used": 3`, `"used": 4`, "tool_runs > used: published 4, recounted 3"},
		"a run with the tool, listed":    {index, `"used": 3`, `"used": 2`, "tool_runs > used: published 2, recounted 3 in the case file"},
		"a comparison without a test":    {index, `"corrected_p": 1,`, `"corrected_p": 0.5,`, "corrected_p: published 0.5, recounted 1"},
		"an interval on few families":    {sessions, `"independent": 1,`, `"independent": 1, "ci95_pct": [-60, -50],`, "no interval below 6 values"},
		"the quality of a side":          {readme, "358 of 425", "359 of 425", "README.md, counts, plain: published tasks passed: 359 of 425"},
		"the size of a side":             {readme, "tokens: 14,506", "tokens: 14,507", "README.md, counts, plain: published tokens: 14,507, recounted tokens: 14,506"},
		"the change of a side":           {readme, "-39.4% (", "-49.4% (", "README.md, counts, tool: published -49.4%"},
		"plain words in the README":      {readme, "tokens: 9,034 | -39.4% (-45.3% to -27.4%) | shorter text in most examples, and quality held |", "tokens: 9,034 | -39.4% (-45.3% to -27.4%) | cheaper, and quality held |", "README.md, counts, tool: published cheaper"},
		"a change in the README":         {readme, "| **-39.4%** |", "| **-41.8%** |", "README.md, counts, tool vs plain: published **-41.8%**"},
		"a solid result in the README":   {readme, "| solid |", "| fragile |", "README.md, counts, tool vs plain: published fragile, recounted solid"},
		"survival in the README":         {readme, "| yes |", "| **no** |", "README.md, counts, tool vs plain: published **no**, recounted yes"},
		"a change in the short table":    {readme, "| **-39.4%** (", "| **-41.8%** (", "README.md, counts, the short table, tool vs plain: published **-41.8%** (-45.3% to -27.4%)"},
		"a row the short table lacks":    {readme, "| part vs whole | not measured | **", "| part vs all | not measured | **", "README.md, shares, the short table, part vs whole: there is no such row"},
		"a side the README leaves out":   {readme, "| control |", "| controls |", "README.md, counts, control: there is no such row"},
		"the totals in the README":       {readme, "4 claim a saving", "5 claim a saving", `README.md: published "5 comparisons were tested and 5 claim`},
		"the totals in the method":       {"docs/METHOD.md", "3 of these", "4 of these", "docs/METHOD.md: published"},
		"the quality in the index":       {index, `"difference_points": -1.4`, `"difference_points": -1.5`, "quality > difference_points: published -1.5, recounted -1.4 in the case file"},
		"the smallest visible change":    {counts, `"visible_pct": -`, `"visible_pct": -5`, "visible_pct: published -5"},
		"the smallest of one question":   {families, `"visible_pct": -46.0`, `"visible_pct": -29.2`, "visible_pct: published -29.2"},
		"a percentile":                   {counts, `"p90": `, `"p90": 9`, "p90: published 9"},
		"the count of one kind":          {families, `"wanted": 6`, `"wanted": 5`, "wanted: published 5, recounted 6"},
		"an exact random-sign test":      {families, `"flip_test_exact": true`, `"flip_test_exact": false`, "flip_test_exact: published false, recounted true"},
		"what took the proof away":       {counts, `"lost_to"`, `"lost"`, `lost_to: published "<nil>"`},
		"the savings of the index":       {index, `"improves": 4`, `"improves": 5`, "luck > improves: published 5, recounted 4"},
		"a claim that nobody made":       {"README.md", "no saving is claimed", "nothing was proven", "published nothing was proven, recounted no saving is claimed"},
		"the survivors of the index":     {index, `"survive": 3`, `"survive": 6`, "luck > survive: published 6, recounted 3"},
		"the luck of the index":          {index, `"expected_false": 0.16`, `"expected_false": 0.05`, "luck > expected_false: published 0.05"},
		"a saving that does not hold":    {index, `"holds_after_correction": false`, `"holds_after_correction": true`, "holds_after_correction: published true, recounted false"},
		"a group in the index":           {index, `"checked"`, `"Checked"`, `the group "checked" is not published`},
		"a kind of fact":                 {familiesCase, `number = 'warning`, `number = 'nothing`, "facts > wanted"},
		"a count of the source":          {"cases/counts/sessions.json", `/5`, `/6`, "outcomes > tasks passed"},
		"a sign test on a score":         {counts, `"sign_test_p": 0.25`, `"sign_test_p": 0.5`, "sign_test_p: published 0.5, recounted 0.25"},
		"a main question":                {"cases/counts/case.toml", "main = true", "main = false", "settled > questions: published 1, recounted 2"},
		"a second question":              {counts, `"second": true`, `"second": false`, "settled > second: published false, recounted true"},
		"why there is no joined number":  {sessions, `"a part is missing: time"`, `"a part is missing: price"`, "weighted > withheld"},
		"why a text is withheld":         {families, `"withheld": "holds`, `"withheld": "has`, "withheld: published"},
		"a file and a reason":            {families, `"withheld": "holds`, `"file": "log-6.raw.txt", "withheld": "holds`, "a withheld text names a file"},
		"a published address":            {evidence + "exhibit-1.txt", "example", "me@host.org", "the published text holds the e-mail address of a person"},
		"a margin":                       {counts, `"margin_points": 10`, `"margin_points": 20`, "margin_points: published 20, recounted 10"},
		"a word on quality":              {counts, `"verdict": "held"`, `"verdict": "better"`, `verdict: published "better", recounted "held"`},
		"a group that is missing":        {families, `"without information`, `"Without information`, `the group "without information still visible" is not published`},
		"a row of the standings":         {counts, `"change_pct": -`, `"change_pct": -9`, "standings"},
		"a claim":                        {counts, `"matches": false`, `"matches": true`, "claims"},
		"a number of the index":          {index, `"corrected_p": 0.0234`, `"corrected_p": 0.0156`, "corrected_p: published 0.0156, recounted 0.0234"},
		"a copy in the index":            {index, `"median": `, `"median": 9`, "in the case file"},
		"the size of the index":          {index, `"verdicts": 5`, `"verdicts": 9`, "verdicts: published 9, recounted 5"},
		"a tool that is switched on":     {best, `"state": "off"`, `"state": "on"`, `state: published "on", recounted "off"`},
		"a way without a tool":           {best, `"plain": "read --short"`, `"plain": "read --long"`, `plain: published "read --long", recounted "read --short"`},
		"a sentence":                     {best, `"sentence": "Work short."`, `"sentence": "Work long."`, `sentence: published "Work long.", recounted "Work short."`},
		"a reason in the choices":        {best, `"candidate"`, `"proven"`, `reason: published "proven", recounted "candidate"`},
		"a total in the choices":         {best, `"total_change_pct": -`, `"total_change_pct": -9`, "total_change_pct: published -9"},
		"a chance in the choices":        {best, `"corrected_p": 0.`, `"corrected_p": 0.9`, "corrected_p: published 0.9"},
		"the version of a tool":          {"cases/counts/case.toml", `sha256 = "0`, `sha256 = "1`, "sha256"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := fixture(t)
			replaceOnce(t, filepath.Join(root, change.file), change.old, change.changed)
			if code, out := run(root); code != 1 || !strings.Contains(out, change.found) {
				t.Errorf("exit %d, expected 1 and %q in:\n%s", code, change.found, out)
			}
		})
	}
}

func TestOneChangeInTheCalibrationIsFound(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]struct{ file, old, changed, found string }{
		"a token count": {result, `"raw": 553`, `"raw": 554`, "tokens > raw: published 554, recounted 553"},
		"a text":        {text, "a", "b", "sha256"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := copyOf(t, "results/evidence/calibration", "cases/calibration")
			if _, out := run(root); strings.Contains(out, change.found) {
				t.Fatalf("%q is there before the change", change.found)
			}
			replaceOnce(t, filepath.Join(root, change.file), change.old, change.changed)
			if code, out := run(root); code != 1 || !strings.Contains(out, change.found) {
				t.Errorf("exit %d, expected 1 and %q in:\n%s", code, change.found, out)
			}
		})
	}
}

func TestMissingFilesAreFound(t *testing.T) {
	for _, file := range []string{
		"results/evidence/families/log-1.raw.txt", "results/counts.json", "results/index.json", "results/best.json", "cases/counts/case.toml",
	} {
		t.Run(file, func(t *testing.T) {
			root := fixture(t)
			if err := os.Remove(filepath.Join(root, file)); err != nil {
				t.Fatal(err)
			}
			if code, out := run(root); code != 1 {
				t.Errorf("exit %d, expected 1:\n%s", code, out)
			}
		})
	}
}

func TestWrongUseIsNotAMatch(t *testing.T) {
	if code, _ := run(t.TempDir()); code != 2 {
		t.Errorf("an empty folder: exit %d, expected 2", code)
	}
	var out bytes.Buffer
	if code := recount(t.Context(), nil, load, &out, &out); code != 2 {
		t.Errorf("no argument: exit %d, expected 2", code)
	}
}

func TestACaseThatCountsNowhereStandsInNoIndex(t *testing.T) {
	twice := func(t *testing.T, declared, published string) string {
		t.Helper()
		root := fixture(t)
		if err := os.CopyFS(filepath.Join(root, "cases/twice"), os.DirFS(filepath.Join(root, "cases/shares"))); err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{".json", ".md"} {
			content, err := os.ReadFile(filepath.Join(root, "results/shares"+kind))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "results/twice"+kind), content, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		replaceOnce(t, filepath.Join(root, "cases/twice/case.toml"), `id = "shares"`, `id = "twice"`+declared)
		replaceOnce(t, filepath.Join(root, "results/twice.json"), `"id": "shares",`, `"id": "twice",`+published)
		return root
	}
	const declared, published = "\napart = \"shares has it\"", `"apart": "shares has it",`
	for name, c := range map[string]struct {
		declared, published string
		code                int
		found               string
	}{
		"it says why":              {declared, published, 0, ""},
		"it does not say it":       {"", "", 1, "cases: twice is not in the index"},
		"only its file says it":    {declared, "", 1, "apart: published"},
		"its file has another why": {declared, `"apart": "nobody knows",`, 1, "apart: published"},
	} {
		if code, out := run(twice(t, c.declared, c.published)); code != c.code || !strings.Contains(out, c.found) {
			t.Errorf("%s: exit %d, expected %d and %q in:\n%s", name, code, c.code, c.found, out)
		}
	}
	root := fixture(t)
	replaceOnce(t, filepath.Join(root, "cases/shares/case.toml"), `id = "shares"`, `id = "shares"`+declared)
	replaceOnce(t, filepath.Join(root, "results/shares.json"), `"id": "shares",`, `"id": "shares",`+published)
	if code, out := run(root); code != 1 || !strings.Contains(out, "cases: the index names shares and no such case counts") {
		t.Errorf("exit %d for a case in the index that counts nowhere:\n%s", code, out)
	}
}
