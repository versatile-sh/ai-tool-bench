package derive

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
)

func timed(repository, tool string, run int, list string) string {
	phase := func(seconds, list string) string {
		return fmt.Sprintf(`{"status":"ok","delegated":false,"exit":1,"wallS":%s,"cpuS":4.5,"memMiB":2.5,"totalFindings":7,"findingsSha256":%q}`, seconds, list)
	}
	return fmt.Sprintf(`{"repo":%q,"tool":%q,"run":%d,"slot":"main","jobKind":"tools","jobId":"j","commit":"c","goVersion":"go1",`+
		`"golangciVersion":"golangci-lint has version 2.16.0 built with go1","vxcCommit":"e1",`+
		`"machine":{"cpuModel":"cpu"},"prep":{"workloadSha256":"w"},"cold":%s,"edit":%s,"noop":%s}`+"\n",
		repository, tool, run, phase("1.23", "x"), phase("0.04", list), phase("0.5", "x"))
}

func linters(t *testing.T, golangci, vxc string) folders {
	t.Helper()
	return folders{"golangci": put(t, "golangci", []byte(golangci)), "vxc": put(t, "vxc", []byte(vxc))}
}

func edited(r lintRun) lintPhase { return r.Edit }

func TestTheFindingsOfARepositoryGiveOneAnswerOverAllItsRuns(t *testing.T) {
	control := strings.Replace(timed("a/b", "golangci", 3, "l"), `"main"`, `"aa"`, 1)
	from := linters(t,
		timed("a/b", "golangci", 2, "l")+timed("a/b", "golangci", 1, "l")+timed("gogs/gogs", "golangci", 1, "l")+control,
		timed("gogs/gogs", "vxc", 1, "l")+timed("a/b", "vxc", 1, "other")+timed("a/b", "vxc", 2, "l"))
	row := func(about, same string) string {
		return "{" + about + `,"processor":"cpu","time_ms":40,"processor_time_ms":4500,"peak_memory_kib":2560,"findings":7,"same_findings":` + same + "}"
	}
	want := "[\n" + strings.Join([]string{
		row(`"repository":"a/b","family":"a/b","tool":"golangci","version":"2.16.0","run":1`, "null"),
		row(`"repository":"a/b","family":"a/b","tool":"golangci","version":"2.16.0","run":2`, "true"),
		row(`"repository":"a/b","family":"a/b","tool":"vxc","commit":"e1","run":1`, "null"),
		row(`"repository":"a/b","family":"a/b","tool":"vxc","commit":"e1","run":2`, "false"),
		row(`"repository":"gogs/gogs","family":"gogs","tool":"golangci","version":"2.16.0","run":1`, "true"),
		row(`"repository":"gogs/gogs","family":"gogs","tool":"vxc","commit":"e1","run":1`, "true"),
	}, ",\n") + "\n]\n"
	if got := text(t, linted(edited), from); got != want {
		t.Errorf("got %s want %s", got, want)
	}
}

func TestTwoLintersAreComparedOnlyOnTheSameWork(t *testing.T) {
	golangci, vxc := timed("a/b", "golangci", 1, "l"), timed("a/b", "vxc", 1, "l")
	if _, err := linted(edited)(linters(t, golangci, vxc)); err != nil {
		t.Error(err)
	}
	for name, change := range map[string][2]string{
		"another processor": {`"cpu"`, `"faster"`},
		"another release":   {`"e1"`, `"e2"`},
		"other files":       {`"w"`, `"x"`},
		"a failed run":      {`"ok"`, `"timeout"`},
		"work of the peer":  {`"delegated":false`, `"delegated":true`},
		"a missing run":     {vxc, ""},
	} {
		if _, err := linted(edited)(linters(t, golangci, strings.Replace(vxc, change[0], change[1], 1))); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestTheTextOfALinterCaseNamesTheVersionsOfItsRecords(t *testing.T) {
	latest := regexp.MustCompile(`The newest releases on \d+ \w+ \d+ are (vxc \d+\.\d+\.\d+ and golangci-lint \d+\.\d+\.\d+)`)
	newest := map[string]bool{}
	for _, s := range sources {
		if !strings.HasPrefix(s.id, "vxc-") {
			continue
		}
		folder := filepath.Join("..", "..", "cases", s.id)
		c, err := manifest.Load(folder)
		if err != nil {
			t.Fatal(err)
		}
		lists, err := decoded[[]lint](filepath.Join(folder, Name))
		if err != nil {
			t.Fatal(err)
		}
		tested := map[string]lint{}
		for _, r := range lists[0] {
			first, known := tested[r.Tool]
			if known && (first.Version != r.Version || first.Commit != r.Commit) {
				t.Fatalf("%s: two versions of %s in one case", s.id, r.Tool)
			}
			tested[r.Tool] = r
		}
		peer, own := tested["golangci"], tested["vxc"]
		sentence := fmt.Sprintf("Version tested: vxc %s against golangci-lint %s. ", own.Version, peer.Version)
		if own.Version == "" {
			sentence = fmt.Sprintf("Version tested: vxc at commit %.8s, ", own.Commit)
		}
		if !strings.Contains(c.Limits, sentence) || !strings.Contains(c.Limits, "against golangci-lint "+peer.Version+". ") {
			t.Errorf("%s was tested with vxc %s and golangci-lint %s, and its limits do not say so: want %q", s.id, own.Version, peer.Version, sentence)
		}
		if changes, given := c.Inputs.Get("changes"); given != (own.Version != "") || given && !strings.Contains(changes.URL, "/"+own.Commit+"/") {
			t.Errorf("%s reads its version from another commit than the tested %s", s.id, own.Commit)
		}
		said := latest.FindStringSubmatch(c.Limits)
		if said == nil {
			t.Fatalf("%s does not name the newest releases", s.id)
		}
		newest[said[1]] = true
	}
	if len(newest) != 1 {
		t.Errorf("every case about vxc names the same newest releases, got %v", newest)
	}
}
