package usage

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestALineIsCutIntoItsCommands(t *testing.T) {
	for line, want := range map[string][][]string{
		`cd src && grep -n 'a | b' x.py | head -5; ls`: {{"cd src"}, {"grep -n 'a | b' x.py", "head -5"}, {"ls"}},
		`echo "one; \"two\"" || true`:                  {{`echo "one; \"two\""`}, {"true"}},
		`find . -name \*.go | xargs wc -l`:             {{`find . -name \*.go`, "xargs wc -l"}},
		"ls\ngit status":                               {{"ls"}, {"git status"}},
		" ; ":                                          nil,
	} {
		got := Pipelines(line)
		if !slices.EqualFunc(got, want, slices.Equal[[]string]) {
			t.Errorf("%q: %q, not %q", line, got, want)
		}
	}
}

func TestTheKindOfACommandIsItsProgram(t *testing.T) {
	for command, want := range map[string]string{
		"LC_ALL=C sudo /usr/bin/grep -rn x .":    "grep",
		"timeout 30 git -C /x --no-pager log -5": "git log",
		"git":                                    "git",
		"sed -n '1,5p' a.py":                     "sed -n",
		"sed -i s/a/b/ a.py":                     "sed other",
		"sed --quiet -n -e 5p a.py":              "sed -n",
		"cat > a.py":                             "cat into a file",
		"cat << EOF":                             "cat into a file",
		"cat a.py":                               "cat",
		"(ls":                                    "ls",
	} {
		if got, ok := Name(command); !ok || got != want {
			t.Errorf("%q is %q, not %q", command, got, want)
		}
	}
	for _, command := range []string{"", "  ", "# grep x", "A=1", "timeout 5"} {
		if got, ok := Name(command); ok {
			t.Errorf("%q runs nothing, but counts as %q", command, got)
		}
	}
}

func TestTheTextOfAHereDocumentIsNoCommand(t *testing.T) {
	for command, want := range map[string]string{
		"cat > a.sh <<'EOF' && ls\ngrep x y\nEOF\nfind .": "cat > a.sh  && ls\nfind .",
		"cat <<-END\n\trm x\n\tEND\nls":                   "cat \nls",
		"cat <<EOF\nEOFX\nEOF":                            "cat ",
		"echo $((1<<2)) && ls":                            "echo $((1<<2)) && ls",
		"cat <<EOF\nnever closed":                         "cat <<EOF\nnever closed",
	} {
		if got := WithoutHereDocuments(command); got != want {
			t.Errorf("%q gives %q, not %q", command, got, want)
		}
	}
}

func TestTheLineOfAToolCallIsFoundInEveryForm(t *testing.T) {
	for input, want := range map[string]string{
		`{"command":"ls -la"}`:                         "ls -la",
		`{"cmd":["bash","-lc","ls | head"]}`:           "ls | head",
		`{"command":["git","status"]}`:                 "git status",
		`{"command":"/bin/bash -lc 'grep \"a b\" c'"}`: `grep "a b" c`,
		`{"command":"bash -lc 'never closed"}`:         "bash -lc 'never closed",
	} {
		var given map[string]any
		if err := json.Unmarshal([]byte(input), &given); err != nil {
			t.Fatal(err)
		}
		if got, ok := Line(given); !ok || got != want {
			t.Errorf("%s: %q, not %q", input, got, want)
		}
	}
	if line, ok := Line(map[string]any{"path": "a.py"}); ok {
		t.Errorf("a call without a command gives %q", line)
	}
}

func session(t *testing.T, line string, results ...string) Counts {
	t.Helper()
	call, err := json.Marshal(map[string]any{"type": "tool_call", "tool_call_id": "a", "input": map[string]any{"command": line}})
	if err != nil {
		t.Fatal(err)
	}
	c := NewCounter()
	events := strings.Join(append([]string{string(call)}, results...), ",")
	if err := c.Add(Session{Issue: "i", Agent: "a", Model: "m", Trajectory: `{"events":[` + events + `]}`}); err != nil {
		t.Fatal(err)
	}
	return c.Counts()
}

func TestTheWayACommandEndsGetsAName(t *testing.T) {
	for _, one := range []struct{ line, result, failure, quiet string }{
		{"grep x a.py", `"content":"","exit_code":1`, "grep: exit 1: prints nothing", ""},
		{"cd src && cat a.py", `"content":"Exit code 1\ncat: a.py: No such file or directory"`, "cat: exit 1: no such file", ""},
		{"ls x", `"content":null,"exit_code":2,"status":"error","error":"{'type': 'shell_non_zero_exit_code', 'exitCode': 2, 'output': \"ls: cannot access 'x': No such file or directory\", 'more': [1, {'a': None}]}"`, "ls: exit 2: no such file", ""},
		{"ls x", `"content":null,"status":"error","error":{"type":"shell_non_zero_exit_code","output":"ls: x: Permission denied"}`, "ls: exit unknown: permission denied", ""},
		{"ls x", `"content":null,"status":"error","error":"{'type': 'rejected', 'output': 'no'}"`, "", ""},
		{"diff a b", `"content":"1c1\n< a\n---\n> b","exit_code":1`, "diff: exit 1: prints a result", ""},
		{"grep 'x(' a.py", `"content":"grep: Unmatched ( or \\(","exit_code":2`, "grep: exit 2: bad pattern", ""},
		{"git show nothing", `"content":"fatal: ambiguous argument 'nothing': unknown revision","exit_code":128`, "git show: exit 128: unknown revision or path", ""},
		{"cat empty", `"content":"","exit_code":0`, "", "cat: exit 0: prints nothing"},
		{"grep -r x .", `"content":"grep: ./a/b.pyc: binary file matches","exit_code":0`, "", "grep: exit 0: grep: PATH: binary file matches"},
		{"ls -l", `"content":"total 42\n-rw a","exit_code":0`, "", "ls: exit 0: total N"},
		{"cat a.py", `"content":"warning: this line stands in the file","exit_code":0`, "", ""},
		{"grep x a.py | head", `"content":"","exit_code":1`, "", ""},
		{"make", `"content":"","exit_code":2`, "", ""},
	} {
		got := session(t, one.line, `{"type":"tool_result","tool_call_id":"a",`+one.result+`}`)
		if !only(got.Failures, one.failure) || !only(got.Quiet, one.quiet) {
			t.Errorf("%q with %s: %v and %v, not %q and %q", one.line, one.result, got.Failures, got.Quiet, one.failure, one.quiet)
		}
	}
}

func only(found map[string]int, want string) bool {
	if want == "" {
		return len(found) == 0
	}
	return maps.Equal(found, map[string]int{want: 1})
}

func TestASessionCountsEachThingOnce(t *testing.T) {
	c := NewCounter()
	twice := `{"events":[
		{"type":"tool_call","tool_call_id":1,"input":{"command":"grep a b | head; grep c d | head"}},
		{"type":"tool_result","tool_call_id":1,"content":"b"},
		{"type":"tool_call","tool_call_id":2,"input":{"command":"grep e f | wc -l"}},
		{"type":"tool_result","tool_call_id":3,"content":"an answer to nobody"},
		{"type":"message","content":"grep is not run here"}]}`
	for _, s := range []Session{{"i", "one", "m", twice}, {"i", "one", "n", twice}, {"j", "two", "n", `{"events":[]}`}} {
		if err := c.Add(s); err != nil {
			t.Fatal(err)
		}
	}
	got := c.Counts()
	if got.Sessions != 3 || got.Issues != 2 || got.Agents != 2 || got.Models != 2 {
		t.Errorf("%+v", got)
	}
	if !maps.Equal(got.Commands, map[string]int{"grep": 2}) || !maps.Equal(got.Pipes, map[string]int{"grep | head": 2}) {
		t.Errorf("a command counts once for each session, and a pipe only when its output came back: %v %v", got.Commands, got.Pipes)
	}
	if one, two := got.ByAgent["one"], got.ByAgent["two"]; one.Sessions != 2 || one.Commands["grep"] != 2 || two.Sessions != 1 || len(two.Commands) != 0 {
		t.Errorf("apart for each agent: %+v and %+v", one, two)
	}
	if got.Looks != 6 || got.Cut != 4 {
		t.Errorf("%d commands that show, %d of them cut: every run counts here", got.Looks, got.Cut)
	}
	if err := c.Add(Session{Trajectory: "{"}); err == nil {
		t.Error("a broken session was accepted")
	}
}

func TestOnlyWhatIsOftenEnoughCanBeChosen(t *testing.T) {
	got := Counts{
		Sessions: 201,
		Commands: map[string]int{"often": 3, "rare": 2}, Pipes: map[string]int{"often": 3, "rare": 2},
		Failures: map[string]int{"often": 5, "rare": 4}, Quiet: map[string]int{"often": 5, "rare": 4},
	}.Chosen()
	for _, kept := range []map[string]int{got.Commands, got.Pipes, got.Failures, got.Quiet} {
		if len(kept) != 1 || kept["often"] == 0 {
			t.Errorf("%v", kept)
		}
	}
}
