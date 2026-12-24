package session

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const readingLib = "../../sessions/reading/lib"

func started(t *testing.T, p *Plan, task Task, patches ...string) string {
	t.Helper()
	dir := t.TempDir()
	if err := copyTree(seedOf(t, p, task.Repo, fetched(t, p, task.Repo)), dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range patches {
		if name == startPatch && !task.has(startPatch) {
			continue
		}
		patch, err := filepath.Abs(filepath.Join(task.Dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("git", "-C", filepath.Join(dir, "repo"), "apply", patch).CombinedOutput(); err != nil {
			t.Fatalf("%s of %s: %v %s", name, task.ID, err, out)
		}
	}
	return dir
}

func printed(t *testing.T, box sandbox.Box, command string) []string {
	t.Helper()
	out := []string{}
	if err := must(Containers(t.Context(), box, command, func(_ time.Duration, raw []byte) { out = append(out, string(raw)) })); err != nil {
		t.Fatalf("%v: %v", err, out)
	}
	return out
}

func checkedReply(t *testing.T, p *Plan, task Task, dir, reply string) Checked {
	t.Helper()
	if err := writeBelow(dir, replyFile, []byte(reply)); err != nil {
		t.Fatal(err)
	}
	done, err := p.Check(t.Context(), Containers, map[string]string{"source": fetched(t, p, task.Repo)}, task, dir)
	if err != nil {
		t.Fatal(err)
	}
	return done
}

type proof struct {
	From struct {
		File string  `json:"file"`
		Find string  `json:"find"`
		Is   string  `json:"is"`
		Was  *string `json:"was"`
	} `json:"from"`
	Needs []string `json:"needs"`
	Old   []string `json:"old"`
	Kept  []struct {
		File  string `json:"file"`
		Text  string `json:"text"`
		Why   string `json:"why"`
		Times int    `json:"times"`
	} `json:"kept"`
	Right []string          `json:"right"`
	Wrong []string          `json:"wrong"`
	Known map[string]string `json:"known"`
}

func proofOf(t *testing.T, task Task) (is proof) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(task.Dir, "proof.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &is); err != nil {
		t.Fatal(err)
	}
	return is
}

func textsBelow(t *testing.T, dir string) map[string]string {
	t.Helper()
	texts := map[string]string{}
	if err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Name() == ".git" {
			return cmp.Or(err, fs.SkipDir)
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		raw, err := os.ReadFile(path)
		if name, _ := filepath.Rel(dir, path); !bytes.ContainsRune(raw, 0) {
			texts[name] = string(raw)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return texts
}

func pasted(t *testing.T, p *Plan, arm Arm, dir, files string) map[string]string {
	t.Helper()
	box := sandbox.Box{Work: dir, Inputs: map[string]string{}, Path: arm.Path, Env: map[string]string{"FILES": files}}
	for _, name := range arm.Inputs {
		box.Inputs[name] = fetched(t, p, name)
	}
	texts, name := map[string]string{}, ""
	for _, line := range printed(t, box, "set -e\ncd /work/repo\n( "+arm.Install+"\n) >&2\ncat ~/given.txt") {
		if file, ok := strings.CutPrefix(line, "==> "); ok && strings.HasSuffix(file, " <==") {
			name = strings.TrimSuffix(file, " <==")
			continue
		}
		texts[name] += line + "\n"
	}
	if len(texts) != len(strings.Fields(files)) {
		t.Fatalf("%s hands over %d files of %q", arm.Name, len(texts), files)
	}
	return texts
}

func (is proof) contradictions(texts map[string]string, seen []int) []string {
	out := []string{}
	for name, text := range texts {
		for i, kept := range is.Kept {
			if kept.File == name {
				seen[i] = max(seen[i], strings.Count(text, kept.Text))
				text = strings.ReplaceAll(text, kept.Text, " ")
			}
		}
		for _, form := range is.Old {
			for _, at := range regexp.MustCompile(form).FindAllStringIndex(text, -1) {
				out = append(out, fmt.Sprintf("%s: %q", name, text[max(0, at[0]-60):min(len(text), at[1]+40)]))
			}
		}
	}
	return out
}

func stands(texts map[string]string, form string) bool {
	find := regexp.MustCompile(form)
	for _, text := range texts {
		if find.MatchString(text) {
			return true
		}
	}
	return false
}

func TestAPlantedFactIsTheOnlyTruthThatASideReceives(t *testing.T) {
	t.Parallel()
	paste := readingPart(t, "esbuild-paste")
	for _, part := range []string{"esbuild-paste", "esbuild-repo"} {
		p := readingPart(t, part)
		for _, task := range p.Queue {
			if !task.has(startPatch) {
				continue
			}
			t.Run(task.ID, func(t *testing.T) {
				t.Parallel()
				is, dir := proofOf(t, task), started(t, p, task, startPatch)
				patch, err := os.ReadFile(filepath.Join(task.Dir, startPatch))
				if err != nil {
					t.Fatal(err)
				}
				if regexp.MustCompile(`(?m)^-([^-]|$)`).Match(patch) && len(is.Old) == 0 || len(is.Needs) == 0 {
					t.Error("start.patch changes something, and proof.json does not say what every side needs and what is old")
				}
				project, repo := textsBelow(t, fetched(t, p, task.Repo)), textsBelow(t, filepath.Join(dir, "repo"))
				for _, form := range is.Old {
					if !stands(project, form) {
						t.Errorf("the project itself never says %q", form)
					}
				}
				requests, files := map[string]string{}, task.Env["FILES"]
				for _, asked := range task.Requests {
					requests["request "+asked.ID] = asked.Text
				}
				if files == "" {
					files = strings.Join(slices.DeleteFunc(slices.Sorted(maps.Keys(repo)), func(name string) bool {
						return filepath.Ext(name) != ".js" || strings.HasPrefix(name, "test") || strings.HasPrefix(name, "example")
					}), " ")
				}
				seen := make([]int, len(is.Kept))
				for _, left := range is.contradictions(requests, seen) {
					t.Errorf("a request says something old: %s", left)
				}
				received := map[string]map[string]string{"the repository": repo}
				for _, arm := range paste.Arms {
					received[arm.Name] = pasted(t, paste, arm, dir, files)
				}
				for side, texts := range received {
					for _, left := range is.contradictions(texts, seen) {
						t.Errorf("%s still says something old: %s", side, left)
					}
					for _, need := range is.Needs {
						if !stands(texts, need) && (side != "esbuild" || part == "esbuild-paste") {
							t.Errorf("%s never says %q", side, need)
						}
					}
				}
				for i, kept := range is.Kept {
					if seen[i] != max(1, kept.Times) || kept.Why == "" {
						t.Errorf("%s says %q %d times, and the reason to keep it is %q", kept.File, kept.Text, seen[i], kept.Why)
					}
				}
			})
		}
	}
}

func says(t *testing.T, task Task, replies []string) string {
	t.Helper()
	raw, err := json.Marshal(replies)
	if err != nil {
		t.Fatal(err)
	}
	box := sandbox.Box{Inputs: map[string]string{"lib": readingLib, "check": filepath.Join(task.Dir, "check")}, Env: map[string]string{"REPLIES": string(raw)}}
	return strings.Join(printed(t, box, "node /inputs/lib/says.mjs try /inputs/check/answer.json"), " ")
}

func TestEveryAnswerComesFromTheSourceAndNearMissesAreRefused(t *testing.T) {
	t.Parallel()
	p := sessionPlan(t, "reading.toml")
	asked := slices.DeleteFunc(slices.Clone(p.Queue), func(task Task) bool { return !task.has("proof.json") })
	page, err := os.ReadFile("../../sessions/reading/README.md")
	if err != nil {
		t.Fatal(err)
	}
	mistakes := 0
	for _, task := range asked {
		mistakes += len(proofOf(t, task).Known)
	}
	for _, want := range []string{fmt.Sprintf("The check of each of the %d questions", len(asked)), fmt.Sprintf("[%d known mistakes]", mistakes)} {
		if !strings.Contains(string(page), want) {
			t.Errorf("README.md does not say %q", want)
		}
	}
	for _, task := range asked {
		t.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			is := proofOf(t, task)
			if len(is.Right) < 3 || len(is.Wrong) < 4 {
				t.Errorf("%d right and %d wrong answers are too few", len(is.Right), len(is.Wrong))
			}
			find := regexp.MustCompile(is.From.Find)
			for name, want := range map[string]*string{fetched(t, p, task.Repo): is.From.Was, filepath.Join(started(t, p, task, startPatch), "repo"): &is.From.Is} {
				text, err := os.ReadFile(filepath.Join(name, is.From.File))
				if err != nil {
					t.Fatal(err)
				}
				switch got := find.FindSubmatch(text); {
				case want == nil && got != nil:
					t.Errorf("the project itself has %q", got[0])
				case want != nil && (got == nil || string(got[1]) != *want):
					t.Errorf("%s has %q, want %q", is.From.File, got, *want)
				}
			}
			said, known := strings.Fields(says(t, task, slices.Concat(is.Right, is.Wrong))), 0
			if len(said) != len(is.Right)+len(is.Wrong) {
				t.Fatalf("%d right and %d wrong answers give %v", len(is.Right), len(is.Wrong), said)
			}
			for i, answer := range slices.Concat(is.Right, is.Wrong) {
				why, mistaken := is.Known[answer]
				if mistaken {
					known++
				}
				switch right := i < len(is.Right); {
				case (said[i] == "yes") != right && !mistaken:
					t.Errorf("the check says %s to %q", said[i], answer)
				case (said[i] == "yes") == right && mistaken:
					t.Errorf("the check judges %q as we do now, so it is no known mistake any more: %s", answer, why)
				}
			}
			if known != len(is.Known) {
				t.Errorf("%d answers are known mistakes of the check, and %d of them are in no list", len(is.Known), len(is.Known)-known)
			}
			if task.has("truth.mjs") {
				truth := func(patches ...string) string {
					box := sandbox.Box{Work: started(t, p, task, patches...), Inputs: map[string]string{"task": task.Dir}}
					return strings.Join(printed(t, box, "node /inputs/task/truth.mjs"), " ")
				}
				if got := truth(startPatch); says(t, task, []string{got}) != "yes" {
					t.Errorf("the running code says %q, which the check refuses", got)
				}
				if got := truth(); task.has(startPatch) && says(t, task, []string{got}) != "no" {
					t.Errorf("the code of the project says %q, which the check takes", got)
				}
			}
		})
	}
}

func TestTheAnswersOfASecondAuthorGiveTheNumbersOfThePage(t *testing.T) {
	t.Parallel()
	p, page := sessionPlan(t, "reading.toml"), filepath.Dir(readingLib)
	raw, err := os.ReadFile(filepath.Join(page, "unseen-answers.json"))
	if err != nil {
		t.Fatal(err)
	}
	var set struct {
		FirstTry struct {
			Refused  int `json:"right_refused"`
			Accepted int `json:"wrong_accepted"`
		} `json:"first_try"`
		Jobs map[string]struct{ Right, Wrong []string }
	}
	if err := json.Unmarshal(raw, &set); err != nil {
		t.Fatal(err)
	}
	right, wrong, refused, accepted := 0, 0, 0, 0
	for _, task := range p.Queue {
		answers, there := set.Jobs[task.ID]
		if !there {
			continue
		}
		right, wrong = right+len(answers.Right), wrong+len(answers.Wrong)
		refused += strings.Count(says(t, task, answers.Right), "no")
		accepted += strings.Count(says(t, task, answers.Wrong), "yes")
	}
	text, err := os.ReadFile(filepath.Join(page, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		fmt.Sprintf("refuses **%d of the %d right ones** and accepts **%d of the %d wrong ones**", refused, right, accepted, wrong),
		fmt.Sprintf("At the first try it refused %d and accepted %d", set.FirstTry.Refused, set.FirstTry.Accepted),
	} {
		if !strings.Contains(string(text), want) {
			t.Errorf("README.md does not say that the check %s", want)
		}
	}
}

func TestEveryChangeIsCheckedByWhatItDoes(t *testing.T) {
	t.Parallel()
	p := sessionPlan(t, "reading.toml")
	shorten := []string{"esbuild --minify-whitespace --log-level=warning", `sed 's/^[[:space:]]*//'`}
	for _, task := range p.Queue {
		if !task.has("solution.patch") {
			continue
		}
		t.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			if got := checkedReply(t, p, task, started(t, p, task), ""); len(failed(got, Works)) == 0 || len(failed(got, Careful)) > 0 {
				t.Errorf("before the work:\n%s", got.Output)
			}
			for _, name := range []string{"solution.patch", "other.patch"} {
				if got := checkedReply(t, p, task, started(t, p, task, name), ""); !got.Correct() {
					t.Errorf("%s:\n%s", name, got.Output)
				}
			}
			if got := checkedReply(t, p, task, started(t, p, task, "careless.patch"), ""); len(failed(got, Works)) > 0 || !slices.Contains(failed(got, Careful), "nothing else broke") {
				t.Errorf("careless.patch:\n%s", got.Output)
			}
			patch, err := os.ReadFile(filepath.Join(task.Dir, "solution.patch"))
			if err != nil {
				t.Fatal(err)
			}
			file := regexp.MustCompile(`(?m)^\+\+\+ b/(.+)$`).FindSubmatch(patch)
			dir := started(t, p, task, "solution.patch")
			box := sandbox.Box{Work: dir, Inputs: map[string]string{"esbuild": fetched(t, p, "esbuild")}, Path: []string{"/inputs/esbuild/package/bin"}, Env: map[string]string{"FILE": string(file[1])}}
			printed(t, box, "cd /work/repo && "+shorten[0]+" <$FILE | "+shorten[1]+" >/tmp/short && cat /tmp/short >$FILE")
			if got := checkedReply(t, p, task, dir, ""); !slices.Equal(failed(got, Works, Careful), []string{"file kept"}) {
				t.Errorf("a file replaced by its short copy:\n%s", got.Output)
			}
		})
	}
}

func TestEveryFactOfAReadingJobStandsInItsSource(t *testing.T) {
	p := sessionPlan(t, "reading.toml")
	for _, task := range p.Queue {
		if task.Facts == nil {
			t.Errorf("%s names no fact", task.ID)
		}
		if err := task.Proven(fetched(t, p, task.Repo)); err != nil {
			t.Error(err)
		}
	}
}

func readingPart(t *testing.T, name string) *Plan {
	t.Helper()
	p := sessionPlan(t, "reading.toml")
	if err := p.Choose(name); err != nil {
		t.Fatal(err)
	}
	return p
}

func text(words string) fakemodel.Block { return fakemodel.Block{Type: "text", Text: words} }

func TestThePastedTextReachesTheModelInItsOwnFormOnEverySide(t *testing.T) {
	p := readingPart(t, "esbuild-paste")
	smaller(p, "minify-paste-koa")
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: fakemodel.Usage{Input: 9, Output: 40}, Blocks: []fakemodel.Block{{Type: "thinking", Text: "799 is unknown"}, bash("pwd; ls -A | wc -l; git status 2>&1 | head -c 23")}},
		{Usage: fakemodel.Usage{Input: 9, Output: 40}, Blocks: []fakemodel.Block{text("The client gets a **503**.")}},
	}}, nil)
	rec := record(t, o.Recorder)
	if len(rec.Comparable()) != 3 {
		t.Fatalf("%d sessions can be compared: %s", len(rec.Comparable()), o.log.String())
	}
	size := map[string]int{}
	for _, row := range rec.Sessions {
		if !row.Passed || row.Request == nil {
			t.Errorf("%s: %+v", row.Arm, row)
		}
		requests := o.main(row)
		first := strings.NewReplacer(`\u003e`, ">", `\u003c`, "<").Replace(string(requests[0].Body))
		size[row.Arm] = len(first)
		for text, there := range map[string]bool{
			"handler throws an error with err.status = 799": true, "==> lib/context.js <==": true, "==> lib/response.js <==": true, "503": true,
			"default to 503": row.Arm != "esbuild", `\n    let statusCode`: row.Arm == "original", "let statusCode = err.status": row.Arm != "esbuild",
			"default to 500": false,
		} {
			if strings.Contains(first, text) != there {
				t.Errorf("%s: %q in the request: %t", row.Arm, text, !there)
			}
		}
		if second := string(requests[1].Body); !strings.Contains(second, `/home/dev/chat\n0\nfatal: not a git reposi`) || strings.Contains(first+second, "/work/repo") {
			t.Errorf("%s: the agent sees a repository: %s", row.Arm, second[max(0, len(second)-500):])
		}
	}
	if size["esbuild"] >= size["no-indent"] || size["no-indent"] >= size["original"] {
		t.Errorf("the first requests have %v characters", size)
	}
	t.Logf("the first requests have %v characters", size)
	o.clean(t)
}

func TestTheAgentCanReadThroughTheToolAndChangeTheOriginal(t *testing.T) {
	p := readingPart(t, "esbuild-repo")
	smaller(p, "minify-repo-semver")
	patch, err := os.ReadFile(filepath.Join(p.Queue[0].Dir, "solution.patch"))
	if err != nil {
		t.Fatal(err)
	}
	use := fakemodel.Usage{Input: 9, Output: 40}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: use, Blocks: []fakemodel.Block{bash("esbuild --minify --log-level=warning <classes/semver.js || printf '%s such tool' no")}},
		{Usage: use, Blocks: []fakemodel.Block{bash("git apply /inputs/fake/solution.patch && git status --short")}},
		{Usage: use, Blocks: []fakemodel.Block{text("Done.")}},
	}}, map[string]string{"solution.patch": string(patch)})
	rec := record(t, o.Recorder)
	if len(rec.Comparable()) != 3 {
		t.Fatalf("%d sessions can be compared: %s", len(rec.Comparable()), o.log.String())
	}
	for _, row := range rec.Sessions {
		if !row.Passed || row.LinesAdded == 0 {
			t.Errorf("%s: %+v", row.Arm, row)
		}
		requests := o.main(row)
		first, second := string(requests[0].Body), string(requests[1].Body)
		for text, arm := range map[string]string{"run `esbuild --minify": "esbuild-command", "run `sed 's/^[[:space:]]*//' FILE": "no-indent-command"} {
			if strings.Contains(first, text) != (row.Arm == arm) {
				t.Errorf("%s: %q is on the wrong side", row.Arm, text)
			}
		}
		if strings.Contains(second, "no such tool") == (row.Arm == "esbuild-command") {
			t.Errorf("%s: the program is on the wrong side", row.Arm)
		}
	}
	o.clean(t)
}
