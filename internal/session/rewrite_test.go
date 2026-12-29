package session

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	buildJudge  = "cat /inputs/task/check/*.jsonl >/work/all && cd /inputs/lib/judge && GOWORK=off go build -o /work/judge main.go judge.go diff.go scan.go read.go && cd /work/repo && "
	applyPlaces = "/work/judge -apply -before /inputs/source -after /work/repo -places "
)

var tooWide = map[string]string{
	"go-any":            `grep -rl --include='*.go' 'interface {}' . | xargs sed -i 's/interface {}/any/g'`,
	"go-replace-all":    `grep -rl --include='*.go' 'strings.Replace(' . | xargs sed -i -E 's/strings\.Replace\((.*), 1\)/strings.ReplaceAll(\1)/'`,
	"go-ioutil":         `echo "var added = 1" >>flag_test.go`,
	"go-test-first":     `sed -i -E 's/func DoTestCases\(m MarkdownToStringFunc, (.*), t TestingT/func DoTestCases(t TestingT, m MarkdownToStringFunc, \1/' testutil/testutil.go`,
	"go-new-request":    `sed -i -E 's/newRequestHost\("GET", ("[^"]*"), /newRequestHost(\1, "GET", /' mux_test.go`,
	"go-insert-route":   `sed -i -E 's/addChild\((\w+), (\w+)\)/addChild(\2, \1)/' tree.go`,
	"go-expected-first": `sed -i 's/func expectParseErrorTSX(t \*testing.T, contents string, expected string)/func expectParseErrorTSX(t *testing.T, expected string, contents string)/' internal/js_parser/ts_parser_test.go`,
	"js-includes":       `grep -rl --include='*.ts' 'indexOf(' src | xargs sed -i 's/indexOf(/includes(/g'`,
	"js-has-own":        `sed -i 's/hasOwnProperty(/hasOwn(/g' src/impl/util.js`,
	"js-throw-error":    `echo 'export const added = 1' >>src/parser/parser.ts`,
	"js-on-error":       `grep -rlE 'onError\(' src/doc src/schema | xargs sed -i -E 's/onError\(/onError(null, /'`,
	"js-strict-equal":   `grep -rl --include='*.js' 'notEqual(' test | xargs sed -i 's/\.notEqual(/.notStrictEqual(/g'`,
	"js-test-fail":      `sed -i 's/^test("arguments/test("other/' test/tests.js`,
}

const takesEqual = `files=$(grep -rlE '\{[^}]*\bequal\b[^}]*\} = require' test) && `

var alsoRight = map[string][]string{
	"go-replace-all": {`grep -rl --include='*.go' 'bytes.Replace(' . | xargs sed -i -E 's/bytes\.Replace\((.*), -1\)/bytes.ReplaceAll(\1)/'`},
	"js-includes":    {`sed -i "s/highlighted.indexOf('<pre') === 0/highlighted.startsWith('<pre')/" src/renderer.ts`},
	"js-strict-equal": {
		takesEqual + `sed -i -E 's/(^|[^.A-Za-z_])equal\(/\1strictEqual(/g; s/\{ equal, strictEqual, /{ strictEqual, /; s/ equal, ok, strictEqual \}/ ok, strictEqual }/; s/\{ equal, /{ strictEqual, /' $files`,
		takesEqual + `sed -i -E "s/^(const \{.*[ ,{])equal\b(.*= require\('node:assert'\))/\1strictEqual: equal\2/" $files`,
	},
}

var losesAName = map[string]string{
	"js-strict-equal": `sed -i 's/{ equal, notEqual } = require/{ strictEqual, notEqual } = require/' test/interceptors/cache-query-params.js`,
}

func afterCommand(t *testing.T, p *Plan, task Task, command string) Checked {
	t.Helper()
	dir, in, _ := workAfter(t, p, task, command)
	done, err := p.Check(t.Context(), Containers, in, task, dir)
	if err != nil {
		t.Fatal(err)
	}
	return done
}

func workAfter(t *testing.T, p *Plan, task Task, command string) (dir string, in map[string]string, said []string) {
	t.Helper()
	source := fetched(t, p, task.Repo)
	dir, in = t.TempDir(), tools(t, p)
	if err := copyTree(seedOf(t, p, task.Repo, source), dir); err != nil {
		t.Fatal(err)
	}
	in["source"] = source
	lib, err := filepath.Abs(p.lib())
	folder, err2 := filepath.Abs(task.Dir)
	if err := errors.Join(err, err2, writeBelow(dir, replyFile, nil)); err != nil {
		t.Fatal(err)
	}
	work := maps.Clone(in)
	work["lib"], work["task"] = lib, folder
	box := sandbox.Box{Work: dir, Inputs: work, Path: p.Path, Env: p.Env, Workdir: "/work/repo", Timeout: 10 * time.Minute}
	if err := must(Containers(t.Context(), box, command, func(_ time.Duration, line []byte) {
		t.Logf("%s", line)
		said = append(said, strings.TrimSpace(string(line)))
	})); err != nil {
		t.Fatal(err)
	}
	return dir, in, said
}

func notPassed(c Checked, unclear bool) (names []string) {
	for _, v := range c.Verdicts {
		if !v.Passed && v.Unclear == unclear {
			names = append(names, v.Name)
		}
	}
	return names
}

func TestTheCheckOfEachRewriteTellsRightFromMissedAndFromUnclear(t *testing.T) {
	t.Parallel()
	p := sessionPlan(t, "rewrite-comby.toml")
	for _, task := range p.Queue {
		t.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			before := afterCommand(t, p, task, "true")
			got := slices.DeleteFunc(notPassed(before, false), func(name string) bool { return name == "import gone" })
			if !slices.Equal(got, []string{"every place"}) || len(notPassed(before, true)) > 0 {
				t.Errorf("the untouched code fails %v:\n%s", got, before.Output)
			}
			after := afterCommand(t, p, task, buildJudge+applyPlaces+"/work/all")
			if !after.Correct() || after.Read != "" || after.Broken != "" {
				t.Errorf("the right result fails %v %s:\n%s", failed(after, Works, Careful), after.Broken, after.Output)
			}
			missed := afterCommand(t, p, task, buildJudge+"grep -v '\"free\":true' /inputs/task/check/places.jsonl | sed 1d >/work/some && "+applyPlaces+"/work/some")
			if !slices.Contains(notPassed(missed, false), "every place") || len(notPassed(missed, true)) > 0 {
				t.Errorf("one missed place is not seen:\n%s", missed.Output)
			}
			wide := afterCommand(t, p, task, buildJudge+applyPlaces+"/work/all\n"+tooWide[task.ID])
			refused := notPassed(wide, false)
			if !slices.Contains(notPassed(wide, true), "nothing else") || slices.Contains(refused, "every place") || (len(refused) == 0) != strings.Contains(wide.Read, "\n+ ") {
				t.Errorf("a change in another place is not unclear, or no reader sees it; refused by %v:\n%s", refused, wide.Output)
			}
			t.Logf("a change in another place is refused by %q", refused)
			for _, more := range alsoRight[task.ID] {
				also := afterCommand(t, p, task, buildJudge+applyPlaces+"/work/all\n"+more)
				if !also.Correct() || bytes.Equal(also.Diff, after.Diff) {
					t.Errorf("another right result fails %v:\n%s", failed(also, Works, Careful), also.Output)
				}
			}
			if more := losesAName[task.ID]; more != "" {
				bad := afterCommand(t, p, task, buildJudge+applyPlaces+"/work/all\n"+more)
				if got := failed(bad, Works, Careful); !slices.Equal(got, []string{"builds"}) || bad.Read != "" {
					t.Errorf("a name that nobody declares fails %v:\n%s", got, bad.Output)
				}
			}
		})
	}
}

const forgets = `/work/all
judged() {
	git add -A
	echo "$1: $(/work/judge -places /inputs/task/check/places.jsonl -before /inputs/source -after /work/repo | grep -E '^(PASS|FAIL|UNCLEAR|COUNT) ' | tr '\n' ',')"
}
judged nothing
for name in fix.js fix.py fix.mjs fix.cjs fix.ts fix.go fix.sh fix.pl fix.rb rule.yaml rule.toml rule.json notes.md notes.txt old.bak fix; do
	echo 'print(1)' >"$name"
	judged "$name"
	git rm -q -f "$name"
done
`

// TestAForgottenFileEndsTheSameInEveryRewrite leaves one script in each finished project, because a rule that sees only some
// languages would favour one side: the rules of codemod are JavaScript, and an agent without a program may write Python.
func TestAForgottenFileEndsTheSameInEveryRewrite(t *testing.T) {
	const right, unclear = "PASS every place,PASS nothing else,", "PASS every place,UNCLEAR nothing else,"
	p := sessionPlan(t, "rewrite-comby.toml")
	for _, task := range p.Queue {
		t.Run(task.ID, func(t *testing.T) {
			_, _, said := workAfter(t, p, task, buildJudge+applyPlaces+forgets)
			if len(said) != 17 || !strings.HasPrefix(said[0], "nothing: "+right) || !strings.Contains(said[0], ",COUNT files 0 0,") {
				t.Fatalf("the right result without another file gives %q", said)
			}
			_, want, _ := strings.Cut(said[1], ": ")
			if !strings.HasPrefix(want, unclear) || !strings.Contains(want, ",COUNT files 1 1,") {
				t.Fatalf("a forgotten script in JavaScript gives %q", want)
			}
			for _, line := range said[2:] {
				if _, got, _ := strings.Cut(line, ": "); got != want {
					t.Errorf("%s\nand a script in JavaScript: %s", line, want)
				}
			}
		})
	}
}

const passesInRun = `cat >slow_test.go <<'E'
package pflag

import (
	"os"
	"testing"
)

func TestSlow(t *testing.T) {
	f, _ := os.OpenFile("/work/out/runs", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	f.WriteString("x")
	if all, _ := f.Stat(); all.Size() < RUN {
		t.Fatal("too slow")
	}
}
E
`

var slowTests = []struct {
	job, command string
	fails        bool
}{
	{"go-ioutil", strings.Replace(passesInRun, "RUN", "2", 1), false},
	{"go-ioutil", strings.Replace(passesInRun, "RUN", "3", 1), true},
	{"go-replace-all", `for file in fuzz_crashes parser/inline_cache parser/list_scaling; do
	printf '\nfunc TestSlow_%s(t *testing.T) {\n\tstart := time.Now()\n\ttime.Sleep(3 * time.Second)\n\tif time.Since(start) > 2*time.Second {\n\t\tt.Fatal("too slow")\n\t}\n}\n' $(basename $file) >>${file}_test.go
done`, false},
	{"go-test-first", `printf '\nfunc TestSlow(t *testing.T) {\n\tif !testing.Short() {\n\t\tt.Fatal("too slow")\n\t}\n}\n' >>extra_test.go`, false},
}

func TestABusyComputerDoesNotFailARewrite(t *testing.T) {
	const title = `prove "own tests" `
	files, err := filepath.Glob("../../sessions/rewrite/tasks/*/check/prove.sh")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(raw), title) != strings.Count(string(raw), title+"twice ") {
			t.Errorf("%s: a failed run of the tests gets no second one", file)
		}
	}
	p := sessionPlan(t, "rewrite-comby.toml")
	for _, slow := range slowTests {
		t.Run(slow.job, func(t *testing.T) {
			task := p.Queue[slices.IndexFunc(p.Queue, func(one Task) bool { return one.ID == slow.job })]
			done := afterCommand(t, p, task, buildJudge+applyPlaces+"/work/all\n"+slow.command)
			if len(done.Verdicts) == 0 || slices.Contains(failed(done, Works), "own tests") != slow.fails {
				t.Errorf("right code with one slow test has to fail: %t\n%s", slow.fails, done.Output)
			}
		})
	}
}

func TestTheRealClientFindsTheRewriteToolOnItsSideOnly(t *testing.T) {
	for tool, version := range map[string]string{"comby": "comby 1.9.0", "codemod": "codemod 2.2.1"} {
		t.Run(tool, func(t *testing.T) {
			p := sessionPlan(t, "rewrite-"+tool+".toml")
			smaller(p, "go-replace-all")
			findsTheRewriteTool(t, p, tool, version, "use strings.ReplaceAll instead of strings.Replace with -1")
		})
	}
}

func findsTheRewriteTool(t *testing.T, p *Plan, tool, version, asks string) {
	t.Helper()
	command := "if command -v " + tool + `; then . /inputs/fake/tool.sh; else . /inputs/fake/sed.sh; fi`
	read := func(kind string) string {
		raw, err := os.ReadFile("../../sessions/rewrite/rules/" + kind + "/go-replace-all.sh")
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: fakemodel.Usage{Input: 3, Output: 20}, Blocks: []fakemodel.Block{bash(command)}},
		{Usage: fakemodel.Usage{Input: 3, Output: 20}, Blocks: []fakemodel.Block{{Type: "text", Text: "All of them use ReplaceAll now."}}},
	}}, map[string]string{"tool.sh": read(tool), "sed.sh": read("sed")})
	rec := record(t, o.Recorder)
	if len(rec.Comparable()) != len(p.Arms) {
		t.Fatalf("%d of %d sessions can be compared: %s", len(rec.Comparable()), len(p.Arms), o.log.String())
	}
	for _, row := range rec.Sessions {
		first := string(o.main(row)[0].Body)
		if !row.Passed || row.Request.ID != p.Queue[0].Requests[0].ID || !strings.Contains(first, asks) {
			t.Errorf("%s: %+v", row.Arm, row)
		}
		for text, arm := range map[string]string{"program " + version + " is installed": tool, "program file 5.44 is installed": "other-note"} {
			if strings.Contains(first, text) != (row.Arm == arm) {
				t.Errorf("%s: the note of %s is there: %t", row.Arm, arm, row.Arm != arm)
			}
		}
		calls := slices.IndexFunc(row.Counts, func(c Count) bool { return c.Name == "tool" })
		if (calls >= 0) != (row.Arm == tool) || calls >= 0 && row.Counts[calls].Right == 0 {
			t.Errorf("%s: the calls of the tool are %+v", row.Arm, row.Counts)
		}
	}
	o.clean(t)
}
