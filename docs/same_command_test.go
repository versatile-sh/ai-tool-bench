package docs

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

func sameMeaning() map[string]struct{ word, why string } {
	return map[string]struct{ word, why string }{
		"toon-json/toon": {"--encode", "toon encodes when a file name ends in .json, and standard input has no name: both calls write the same bytes for the 17 files of toon-json"},
	}
}

func shellCalls(script string) [][]string {
	var all [][]string
	var words []string
	var word strings.Builder
	var quote rune
	started, output := false, false
	flush := func() {
		said := word.String()
		if started && !output && !slices.Contains([]string{"{file}", "$FILES", "$f"}, said) {
			if strings.HasPrefix(said, "$INPUT_") || strings.HasPrefix(said, "/inputs/") {
				said = path.Base(said)
			}
			words = append(words, said)
		}
		output = output && !started
		started = false
		word.Reset()
	}
	end := func() {
		flush()
		if len(words) > 0 {
			all = append(all, words)
		}
		words = nil
	}
	for i, text := 0, []rune(script+"\n\n"); i < len(text)-1; i++ {
		c, next := text[i], text[i+1]
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case c == '\\' && quote != '\'' && (quote == 0 || strings.ContainsRune("\"\\$`", next)):
			word.WriteRune(next)
			i++
		case quote != 0:
			word.WriteRune(c)
		case c == '\'' || c == '"':
			quote, started = c, true
		case c == ' ' || c == '\t' || c == '<':
			flush()
		case c == '>':
			flush()
			output = true
		case c == '|' && next != '|':
			flush()
			words = append(words, "|")
		case strings.ContainsRune("\n;&|", c):
			end()
		default:
			started = true
			word.WriteRune(c)
		}
	}
	end()
	return all
}

func commandProblem(script, run, meansNothing string) string {
	alone, found := shellCalls(run), false
	if len(alone) != 1 {
		return "the test of single texts has more than one command"
	}
	for _, call := range shellCalls(script) {
		if call[0] != alone[0][0] {
			continue
		}
		if kept := slices.DeleteFunc(slices.Clone(call), func(word string) bool { return word == meansNothing }); !slices.Equal(kept, alone[0]) {
			return fmt.Sprintf("the recording ran %q, and the test of single texts %q", call, alone[0])
		}
		found = true
	}
	if !found {
		return fmt.Sprintf("the recording never ran %q", alone[0])
	}
	return ""
}

func plannedInputs(t *testing.T, side, install string) []string {
	t.Helper()
	plans, err := filepath.Glob(filepath.Join(root(t), "sessions", "*.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range plans {
		var plan struct {
			Arms []struct {
				Name, Install string
				Inputs        []string
			}
		}
		if _, err := toml.DecodeFile(file, &plan); err != nil {
			t.Fatal(err)
		}
		for _, arm := range plan.Arms {
			if arm.Name == side && arm.Install == install {
				return append([]string{}, arm.Inputs...)
			}
		}
	}
	return nil
}

func pastedProblem(t *testing.T, rec session.Recording, arm result.Arm, cases map[string]manifest.Case) string {
	t.Helper()
	test, side, _ := strings.Cut(arm.Pasted, "/")
	at := slices.IndexFunc(cases[test].Arms, func(a result.Arm) bool { return a.Name == side })
	if at < 0 || cases[test].Arms[at].Run == "" {
		return "no test runs that side"
	}
	single := cases[test].Arms[at]
	recorded, _ := rec.Commands.Get(arm.Name)
	if problem := commandProblem(recorded.Install, single.Run, sameMeaning()[arm.Pasted].word); problem != "" {
		return problem
	}
	inputs := plannedInputs(t, arm.Name, recorded.Install)
	switch {
	case inputs == nil:
		return "no plan has the command of the recording"
	case rec.Image != sandbox.Image:
		return "the recording was made in another image"
	case (arm.Tool == nil) != (single.Tool == nil):
		return "only one of the two sides names a tool"
	case arm.Tool == nil:
		return ""
	case arm.Tool.Name != single.Tool.Name || arm.Tool.Version != single.Tool.Version:
		return "the tool or its version is another one"
	}
	pinned, _ := cases[test].Inputs.Get(single.Tool.Input)
	if !slices.ContainsFunc(inputs, func(name string) bool { return reflect.DeepEqual(rec.Inputs[name], pinned) }) {
		return "the tool comes from another download"
	}
	return ""
}

func casesAndRecordings(t *testing.T) (cases map[string]manifest.Case, recordings map[string]session.Recording) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "cases", "*", "case.toml"))
	if err != nil {
		t.Fatal(err)
	}
	cases, recordings = map[string]manifest.Case{}, map[string]session.Recording{}
	for _, file := range files {
		c, err := manifest.Load(filepath.Dir(file))
		if err != nil {
			t.Fatal(err)
		}
		cases[c.ID] = c
		if !slices.ContainsFunc(c.Arms, func(a result.Arm) bool { return a.Pasted != "" }) {
			continue
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(file), "recording.json")); err != nil {
			t.Fatal(err)
		}
		var rec session.Recording
		load(t, "cases/"+c.ID+"/recording.json", &rec)
		recordings[c.ID] = rec
	}
	return cases, recordings
}

func TestAPastedTextComesFromTheCommandOfTheSideThatItNames(t *testing.T) {
	cases, recordings := casesAndRecordings(t)
	compared, excused := 0, sameMeaning()
	for id, rec := range recordings {
		for _, arm := range cases[id].Arms {
			if arm.Pasted == "" {
				continue
			}
			compared++
			delete(excused, arm.Pasted)
			if problem := pastedProblem(t, rec, arm, cases); problem != "" {
				t.Errorf("%s: the side %s says pasted = %q, but %s", id, arm.Name, arm.Pasted, problem)
			}
		}
	}
	if compared < 5 {
		t.Errorf("only %d sides were compared", compared)
	}
	for side, one := range excused {
		t.Errorf("nobody pastes a text of %s, so %s needs no excuse any more", side, one.word)
	}
}

func TestAnotherCommandForAPastedTextIsNoticed(t *testing.T) {
	cases, recordings := casesAndRecordings(t)
	const id = "work-esbuild-paste"
	at := slices.IndexFunc(cases[id].Arms, func(a result.Arm) bool { return a.Name == "esbuild" })
	for name, edit := range map[string]func(*session.Recording, *result.Arm){
		"nothing":                         func(*session.Recording, *result.Arm) {},
		"the other side of the same tool": func(_ *session.Recording, a *result.Arm) { a.Pasted = "esbuild-minify/minify-whitespace" },
		"the side of another tool":        func(_ *session.Recording, a *result.Arm) { a.Pasted = "toon-json/jq-compact" },
		"a side that is not there":        func(_ *session.Recording, a *result.Arm) { a.Pasted = "esbuild-minify/minfy" },
		"a test that is not there":        func(_ *session.Recording, a *result.Arm) { a.Pasted = "esbuild/minify" },
		"a side of a recording":           func(_ *session.Recording, a *result.Arm) { a.Pasted = "work-toon/toon" },
		"another version":                 func(_ *session.Recording, a *result.Arm) { a.Tool = &result.Tool{Name: "esbuild", Version: "0.28.1"} },
		"no tool":                         func(_ *session.Recording, a *result.Arm) { a.Tool = nil },
		"another download":                func(r *session.Recording, _ *result.Arm) { r.Inputs = map[string]result.Input{} },
		"another image":                   func(r *session.Recording, _ *result.Arm) { r.Image = "node:24" },
		"no recorded command":             func(r *session.Recording, _ *result.Arm) { r.Commands = nil },
	} {
		rec, arm := recordings[id], cases[id].Arms[at]
		edit(&rec, &arm)
		if problem := pastedProblem(t, rec, arm, cases); (problem == "") != (name == "nothing") {
			t.Errorf("%s: got %q", name, problem)
		}
	}
	for script, same := range map[string]bool{
		"tidy -c 's/a b/<c>/' \"$FILES\" >~/given.txt\nmkdir ~/chat":                           true,
		"for f in $FILES; do echo \"$f\"; tidy '-c' \"s/a b/<c>/\" <\"$f\" || exit 1; done >x": true,
		"tidy -c 's/a b/<c>/' -l \"$FILES\"":                                                   false,
		"tidy 's/a b/<c>/' \"$FILES\"":                                                         false,
		"tidy -c 's/a  b/<c>/' \"$FILES\"":                                                     false,
		"tidy -c 's/a b/<c>/' \"$FILES\" | head":                                               false,
		"tidy -c 's/a b/<c>/' \"$FILES\"; tidy -l \"$FILES\"":                                  false,
		"cat \"$FILES\"": false,
	} {
		if problem := commandProblem(script, `$INPUT_TIDY/bin/tidy -c "s/a b/<c>/" < {file}`, ""); (problem == "") != same {
			t.Errorf("%q: got %q", script, problem)
		}
	}
	if commandProblem("tidy --quiet -c \"$FILES\"", "tidy -c {file}", "--quiet") != "" || commandProblem("tidy --quiet -l \"$FILES\"", "tidy -c {file}", "--quiet") == "" {
		t.Error("one word with no meaning excuses only itself")
	}
}
