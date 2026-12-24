package session

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

var codeTools = map[string]string{"ast-grep-outline": "ast-grep,", "yek-packed": "yek,", "difftastic": "difft,"}

const codeLook = `
cd /work/repo
echo "subjects $(git log --all --format=%s | tr '\n' ',')"
echo "older states $( (git reflog; git stash list) | wc -l)"
echo "changed $(git status --short | wc -l)"
echo "tools $(for tool in ast-grep yek difft; do command -v $tool >/dev/null && printf %s, $tool; done)"
echo "outline $(ast-grep outline "$FILE" 2>/dev/null | wc -l)"
defs=$(sed -n "s|^Use .\(grep -nE '.*' \)<file>.*|\1\"\$FILE\"|p" ~/.claude/CLAUDE.md 2>/dev/null || :)
echo "definitions $(eval "${defs:-true}" | wc -l)"
echo received
[ -z "$GIVEN" ] || cat "$GIVEN"
git diff
`

func installed(t *testing.T, p *Plan, task Task, arm Arm, file string) (dir, received string, said map[string]string) {
	t.Helper()
	dir = t.TempDir()
	if err := copyTree(seedOf(t, p, task.Repo, fetched(t, p, task.Repo)), dir); err != nil {
		t.Fatal(err)
	}
	here, err := filepath.Abs(task.Dir)
	if err != nil {
		t.Fatal(err)
	}
	box := sandbox.Box{Work: dir, Inputs: map[string]string{"task": here}, Path: arm.Path, Env: map[string]string{"FILE": file}}
	for _, name := range arm.Inputs {
		box.Inputs[name] = fetched(t, p, name)
	}
	maps.Copy(box.Env, task.Env)
	maps.Copy(box.Env, arm.Env)
	lines, said := printed(t, box, applyStart+"( "+arm.Install+"\n) >&2\n"+codeLook), map[string]string{}
	for i, line := range lines {
		if line == "received" {
			return dir, strings.Join(lines[i+1:], "\n") + "\n", said
		}
		at := strings.LastIndex(line, " ")
		said[line[:at]] = line[at+1:]
	}
	t.Fatalf("%s of %s says %q", arm.Name, task.ID, lines)
	return "", "", nil
}

func unpacked(text string) map[string]string {
	texts, name := map[string]string{}, ""
	head := regexp.MustCompile(`^(?:>>>> (.+)|==> (.+) <==)$`)
	for line := range strings.Lines(text) {
		if found := head.FindStringSubmatch(strings.TrimSuffix(line, "\n")); found != nil {
			name = found[1] + found[2]
			continue
		}
		texts[name] += line
	}
	return texts
}

func TestEverySideOfACodeJobReceivesThePlantedFactAndOnlyItsOwnTool(t *testing.T) {
	t.Parallel()
	for _, part := range []string{"ast-grep-repo", "yek-repo", "difftastic-repo"} {
		p := readingPart(t, part)
		if len(p.Queue) != 13 {
			t.Errorf("%s has %d jobs", part, len(p.Queue))
		}
		for _, task := range p.Queue {
			t.Run(task.ID, func(t *testing.T) {
				t.Parallel()
				is, seen := proofOf(t, task), map[string][]int{}
				patch, err := os.ReadFile(filepath.Join(task.Dir, startPatch))
				if err != nil {
					t.Fatal(err)
				}
				changed := 0
				if part == "difftastic-repo" {
					changed = strings.Count("\n"+string(patch), "\ndiff --git ")
				}
				requests := map[string]string{}
				for _, asked := range task.Requests {
					requests["request "+asked.ID] = asked.Text
				}
				for _, left := range is.contradictions(requests, make([]int, len(is.Kept))) {
					t.Errorf("a request says something old: %s", left)
				}
				for _, arm := range p.Arms {
					dir, received, said := installed(t, p, task, arm, is.From.File)
					if said["subjects"] != "Start," || said["older states"] != "0" || said["changed"] != strconv.Itoa(changed) {
						t.Errorf("%s begins with %v", arm.Name, said)
					}
					if said["tools"] != codeTools[arm.Name] {
						t.Errorf("%s can call %q", arm.Name, said["tools"])
					}
					for what, side := range map[string]string{"outline": "ast-grep-outline", "definitions": "grep-definitions"} {
						if lines, err := strconv.Atoi(said[what]); err != nil || (lines >= 5) != (arm.Name == side) {
							t.Errorf("%s has %q lines of the %s", arm.Name, said[what], what)
						}
					}
					places := map[string]map[string]string{"repository": textsBelow(t, filepath.Join(dir, "repo"))}
					switch {
					case part == "difftastic-repo":
						for _, fact := range task.Facts.Read {
							if !fact.find.MatchString(received) {
								t.Errorf("%s does not show the slip:\n%s", arm.Name, received)
							}
						}
						byStructure := regexp.MustCompile(`(?m)^\S+ --- (\d+/\d+ --- )?\w+`).MatchString(received)
						around := regexp.MustCompile(`(?m)^ `).MatchString(received)
						if byStructure != (arm.Name == "difftastic") || strings.Contains(received, "\n@@ ") == byStructure || !byStructure && around != (arm.Name == "git-diff") {
							t.Errorf("%s shows the change in another form:\n%s", arm.Name, received)
						}
					case arm.Env["GIVEN"] != "":
						places["text"] = unpacked(received)
						if len(places["text"]) < 4 || strings.Contains(received, "\n==> ") != (arm.Name == "cat-packed") {
							t.Errorf("%s hands over %d files", arm.Name, len(places["text"]))
						}
					case received != "\n":
						t.Errorf("%s receives %q", arm.Name, received)
					}
					for place, texts := range places {
						if seen[place] == nil {
							seen[place] = make([]int, len(is.Kept))
						}
						for _, left := range is.contradictions(texts, seen[place]) {
							t.Errorf("the %s of %s still says something old: %s", place, arm.Name, left)
						}
						for _, need := range is.Needs {
							if !stands(texts, need) {
								t.Errorf("the %s of %s never says %q", place, arm.Name, need)
							}
						}
					}
				}
				for i, kept := range is.Kept {
					if seen["repository"][i] != max(1, kept.Times) || kept.Why == "" {
						t.Errorf("%s says %q %d times, and the reason to keep it is %q", kept.File, kept.Text, seen["repository"][i], kept.Why)
					}
				}
			})
		}
	}
}

func TestTheAgentOfACodeJobReachesTheToolOnItsOwnSideOnly(t *testing.T) {
	for job, c := range map[string]struct {
		part, command, answer string
		first, second         map[string]string
	}{
		"outline-cobra": {
			"ast-grep-repo", "ast-grep outline command.go | head -30 || :", "3",
			map[string]string{"Use `ast-grep outline <file>`": "ast-grep-outline", "Use `grep -nE '": "grep-definitions"},
			map[string]string{"type Command struct": "ast-grep-outline"},
		},
		"pack-koa": {
			"yek-repo", "yek --no-config lib | head -3 || :", "5",
			map[string]string{">>>> application.js": "yek-packed", "==> lib/application.js <==": "cat-packed"},
			map[string]string{">>>> application.js": "yek-packed"},
		},
		"diff-gjson": {
			"difftastic-repo", "git diff", "ParseFloat(val, 32), it was 64",
			nil,
			map[string]string{"gjson.go --- 1/": "difftastic"},
		},
	} {
		t.Run(job, func(t *testing.T) {
			p := readingPart(t, c.part)
			smaller(p, job)
			use := fakemodel.Usage{Input: 9, Output: 40}
			o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
				{Usage: use, Blocks: []fakemodel.Block{bash("pwd; " + c.command)}},
				{Usage: use, Blocks: []fakemodel.Block{text(c.answer)}},
			}}, nil)
			rec := record(t, o.Recorder)
			if len(rec.Comparable()) != 3 {
				t.Fatalf("%d sessions can be compared: %s", len(rec.Comparable()), o.log.String())
			}
			for _, row := range rec.Sessions {
				if !row.Passed || row.LinesAdded != 0 || row.LinesRemoved != 0 {
					t.Errorf("%s: %+v", row.Arm, row)
				}
				unescaped := strings.NewReplacer(`\u003e`, ">", `\u003c`, "<", `\u0026`, "&")
				requests := o.main(row)
				first, second := unescaped.Replace(string(requests[0].Body)), unescaped.Replace(string(requests[1].Body))
				second = second[strings.LastIndex(second, "tool_result"):]
				second = second[:strings.Index(second, `"is_error"`)]
				t.Logf("%s: the first request has %d characters, and the command gave %.300s", row.Arm, len(first), second)
				for text, arm := range c.first {
					if strings.Contains(first, text) != (row.Arm == arm) {
						t.Errorf("%s: %q is on the wrong side", row.Arm, text)
					}
				}
				for text, arm := range c.second {
					if strings.Contains(second, text) != (row.Arm == arm) {
						t.Errorf("%s: %q came back on the wrong side: %s", row.Arm, text, second)
					}
				}
				if !strings.Contains(second, "/work/repo") {
					t.Errorf("%s does not start in the repository: %s", row.Arm, second)
				}
			}
			o.clean(t)
		})
	}
}

func TestTheRequestsForAstGrepAndYekLedToACallOfATool(t *testing.T) {
	t.Parallel()
	page := filepath.Dir(readingLib)
	raw, err := os.ReadFile(filepath.Join(page, "led-to-a-call.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	led := map[string]bool{}
	for line := range strings.Lines(string(raw)) {
		var one Row
		if err := json.Unmarshal([]byte(line), &one); err != nil {
			t.Fatal(err)
		}
		led[one.Task+" "+one.Request.SHA256] = one.ToolCalls > 0
	}
	asked, proven := 0, 0
	for _, part := range []string{"ast-grep-words", "yek-words"} {
		for _, task := range readingPart(t, part).Queue {
			for run := range task.Requests {
				_, is := task.asked(run + 1)
				asked++
				if led[task.ID+" "+is.SHA256] {
					proven++
				} else {
					t.Logf("%s: no session shows that request %s leads to a call of a tool", task.ID, is.ID)
				}
			}
		}
	}
	text, err := os.ReadFile(filepath.Join(page, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("**%d of the %d requests** led to a call of a tool", proven, asked); asked-proven > 3 || !strings.Contains(string(text), want) {
		t.Errorf("README.md has to say %q, and at most 3 may be missing", want)
	}
}
