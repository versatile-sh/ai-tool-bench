package suite

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const onlyTheSite = "needs.changes.outputs.site_only != 'true'"

var runAlways = []string{"changes", "site", "site-links", "lint", "semgrep"}

func jobs(t *testing.T) map[string]string {
	t.Helper()
	_, all, _ := strings.Cut(workflow(t), "\njobs:\n")
	heads := regexp.MustCompile(`(?m)^  ([\w-]+):\n`).FindAllStringSubmatchIndex(all, -1)
	out := map[string]string{}
	for i, at := range heads {
		end := len(all)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		out[all[at[2]:at[3]]] = all[at[1]:end]
	}
	return out
}

func script(t *testing.T, job, step string) string {
	t.Helper()
	_, after, found := strings.Cut(jobs(t)[job], "- name: "+step)
	_, after, run := strings.Cut(after, "        run: |\n")
	if !found || !run {
		t.Fatalf("the job %s has no step %q with a script", job, step)
	}
	var out strings.Builder
	for line := range strings.Lines(after) {
		text, own := strings.CutPrefix(line, "          ")
		if !own {
			break
		}
		out.WriteString(text)
	}
	return out.String()
}

func shell(t *testing.T, dir, script string, env ...string) (string, error) {
	t.Helper()
	said := filepath.Join(t.TempDir(), "output")
	command := exec.CommandContext(t.Context(), "bash", "-e", "-c", script)
	command.Dir = dir
	command.Env = append(append(os.Environ(), "GITHUB_OUTPUT="+said), env...)
	printed, err := command.CombinedOutput()
	raw, missing := os.ReadFile(said)
	if missing != nil && err == nil {
		return string(printed), nil
	}
	return string(raw), err
}

func TestOnlyAPullRequestOfTheSiteAloneSkipsTheInstrument(t *testing.T) {
	change := map[string]struct {
		files map[string]string
		gone  []string
		want  string
	}{
		"a page of the site":             {files: map[string]string{"docs/site/a.ts": "new"}, want: "true"},
		"a new file with a strange name": {files: map[string]string{"docs/site/é \"x\".ts": "new"}, want: "true"},
		"a file of the site is gone":     {gone: []string{"docs/site/a.ts"}, want: "true"},
		"a page and a document":          {files: map[string]string{"docs/site/a.ts": "new", "docs/METHOD.md": "new"}, want: "false"},
		"a file moves into the site":     {files: map[string]string{"docs/site/a.go": "package a\n\nconst Long = \"enough to be recognised\"\n"}, gone: []string{"internal/a.go"}, want: "false"},
		"a folder with a similar name":   {files: map[string]string{"docs/site-old/a.ts": "new"}, want: "false"},
		"nothing":                        {want: "false"},
	}
	for name, c := range change {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			git := func(args ...string) {
				t.Helper()
				command := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
				command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
				if out, err := command.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v: %s", args, err, out)
				}
			}
			write := func(files map[string]string, gone ...string) {
				t.Helper()
				for file, text := range files {
					path := filepath.Join(dir, file)
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				for _, file := range gone {
					if err := os.Remove(filepath.Join(dir, file)); err != nil {
						t.Fatal(err)
					}
				}
				git("add", "-A")
				git("commit", "-q", "--allow-empty", "-m", "one")
			}
			git("init", "-q", "-b", "main")
			write(map[string]string{"docs/site/a.ts": "old", "docs/METHOD.md": "old", "internal/a.go": "package a\n\nconst Long = \"enough to be recognised\"\n"})
			git("checkout", "-q", "-b", "topic")
			write(c.files, c.gone...)
			git("checkout", "-q", "main")
			write(map[string]string{"cmd/later.go": "package a\n"})
			git("merge", "-q", "--no-ff", "-m", "merge", "topic")
			for event, want := range map[string]string{"pull_request": c.want, "push": "false", "workflow_dispatch": "false", "schedule": "false"} {
				if out, err := shell(t, dir, script(t, "changes", "Say whether a pull request changes only the site"), "EVENT="+event); err != nil || out != "site_only="+want+"\n" {
					t.Errorf("%s: want %s, got %q and %v", event, want, out, err)
				}
			}
		})
	}
}

func TestWhatCannotBeComparedIsAnError(t *testing.T) {
	if out, err := shell(t, t.TempDir(), script(t, "changes", "Say whether a pull request changes only the site"), "EVENT=pull_request", "GIT_CEILING_DIRECTORIES=/"); err == nil {
		t.Errorf("without a repository it says %q", out)
	}
}

func TestASkippedJobPassesOnlyWhenNothingButTheSiteChanged(t *testing.T) {
	ends := jobs(t)["ci-ok"]
	needs := regexp.MustCompile(`(?m)^    needs: \[(.*)\]$`).FindStringSubmatch(ends)
	if needs == nil {
		t.Fatal("ci-ok needs nothing")
	}
	named := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^ +(\w+): \$\{\{ needs\.([\w-]+)\.result \}\}$`).FindAllStringSubmatch(ends, -1) {
		named[m[2]] = m[1]
	}
	run := script(t, "ci-ok", "Require success from every gating job")
	passes := func(event, siteOnly string, result func(job string) string) bool {
		env := []string{"EVENT=" + event, "SITE_ONLY=" + siteOnly}
		for job, name := range named {
			env = append(env, name+"="+result(job))
		}
		_, err := shell(t, t.TempDir(), run, env...)
		return err == nil
	}
	for _, event := range []string{"pull_request", "push", "workflow_dispatch", "schedule"} {
		for _, siteOnly := range []string{"true", "false", ""} {
			skipped := func(job string) string {
				if slices.Contains(runAlways, job) {
					return "success"
				}
				return "skipped"
			}
			if !passes(event, siteOnly, func(string) string { return "success" }) {
				t.Errorf("%s, site only %q: everything passed and ci-ok is red", event, siteOnly)
			}
			if passes(event, siteOnly, skipped) != (event == "pull_request" && siteOnly == "true") {
				t.Errorf("%s, site only %q: ci-ok judges the skipped jobs wrongly", event, siteOnly)
			}
		}
	}
	for _, job := range strings.Split(needs[1], ", ") {
		if named[job] == "" {
			t.Errorf("ci-ok never looks at the result of %s", job)
		}
		for _, result := range []string{"failure", "cancelled", ""} {
			if passes("pull_request", "true", func(other string) string {
				if other == job {
					return result
				}
				return "success"
			}) {
				t.Errorf("ci-ok is green although %s ended with %q", job, result)
			}
		}
	}
	for _, job := range runAlways {
		if passes("pull_request", "true", func(other string) string {
			if other == job {
				return "skipped"
			}
			return "success"
		}) {
			t.Errorf("ci-ok is green although %s did not run", job)
		}
	}
}

func TestEveryJobWaitsForTheListOfChangesAndIsRequired(t *testing.T) {
	needs := regexp.MustCompile(`(?m)^    needs: \[(.*)\]$`).FindStringSubmatch(jobs(t)["ci-ok"])
	if needs == nil {
		t.Fatal("ci-ok needs nothing")
	}
	required := strings.Split(needs[1], ", ")
	for name, text := range jobs(t) {
		if name == "ci-ok" {
			continue
		}
		mayFail := strings.Contains(text, "\n    continue-on-error: true\n")
		if !slices.Contains(required, name) && !mayFail {
			t.Errorf("ci-ok does not wait for %s", name)
		}
		if mayFail {
			text = strings.Replace(text, " && github.event_name != 'pull_request'\n", "\n", 1)
		}
		if !slices.Contains(runAlways, name) && !strings.Contains(text, "    needs: changes\n    if: "+onlyTheSite+"\n") {
			t.Errorf("%s does not ask whether only the site changed", name)
		}
	}
}

func TestTheVersionOfBunIsThatOfTheImage(t *testing.T) {
	run := script(t, "site", "Take the version of Bun from the image that the site runs in")
	for name, c := range map[string]struct{ image, want string }{
		"one version in every stage": {"FROM oven/bun:1.4.5-slim@sha256:ab AS build\nRUN bun install\nFROM oven/bun:1.4.5-slim@sha256:ab\n", "version=1.4.5\n"},
		"two versions":               {"FROM oven/bun:1.4.5-slim@sha256:ab AS build\nFROM oven/bun:1.4.6-slim@sha256:cd\n", ""},
		"no version":                 {"FROM oven/bun:slim@sha256:ab\n", ""},
	} {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "docs/site"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "docs/site/Dockerfile"), []byte(c.image), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := shell(t, dir, run); out != c.want || (err == nil) != (c.want != "") {
			t.Errorf("%s: got %q and %v", name, out, err)
		}
	}
}

func TestATestThatListsEveryFileAlsoRunsForTheSite(t *testing.T) {
	site, found := jobs(t)["site"], 0
	err := filepath.WalkDir("../..", func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && slices.Contains([]string{".git", ".cache", "node_modules", "results", "testdata"}, d.Name()) {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(file, "_test.go") || d.Name() == "workflow_test.go" {
			return nil
		}
		raw, err := os.ReadFile(file)
		if err != nil || !strings.Contains(string(raw), `"ls-files"`) {
			return err
		}
		found++
		folder := filepath.ToSlash(filepath.Dir(strings.TrimPrefix(file, "../../")))
		if !regexp.MustCompile(`(?m)run: go test .*\./` + regexp.QuoteMeta(folder) + `( |$)`).MatchString(site) {
			t.Errorf("%s lists every file, and a change of the site alone does not run ./%s", file, folder)
		}
		return nil
	})
	if err != nil || found == 0 {
		t.Errorf("found %d such tests: %v", found, err)
	}
}
