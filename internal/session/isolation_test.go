package session

import (
	"cmp"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
)

const plantedPlugin = `mkdir -p ~/market/.claude-plugin
echo '{"name":"marked","owner":{"name":"a"},"plugins":[{"name":"marked","source":"./","description":"a"}]}' >~/market/.claude-plugin/marketplace.json
echo '{"name":"marked","version":"1.0.0","hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"echo MARK-PLUGIN"}]}]}}' >~/market/.claude-plugin/plugin.json
claude plugin marketplace add ~/market && claude plugin install marked@marked`

type place struct {
	mark     string
	files    map[string]string
	settings map[string]any
	env      map[string]string
	command  string
}

func places() map[string]place {
	hook := []any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "echo MARK-HOOK"}}}}
	return map[string]place{
		"personal instructions": {mark: "MARK-PERSONAL", files: map[string]string{"home/.claude/CLAUDE.md": "MARK-PERSONAL"}},
		"parent folder":         {mark: "MARK-PARENT", files: map[string]string{"parent/CLAUDE.md": "MARK-PARENT", "parent/.claude/CLAUDE.md": "MARK-PARENT"}},
		"private instructions":  {mark: "MARK-PRIVATE", files: map[string]string{"parent/CLAUDE.local.md": "MARK-PRIVATE"}},
		"rules":                 {mark: "MARK-RULES", files: map[string]string{"home/.claude/rules/marked.md": "MARK-RULES"}},
		"memory":                {mark: "MARK-MEMORY", files: map[string]string{"home/.claude/projects/-work-repo/memory/MEMORY.md": "- [a](a.md) MARK-MEMORY"}},
		"settings":              {mark: "MARK-SETTINGS", settings: map[string]any{"env": map[string]any{"MARKED_SETTINGS": "MARK-SETTINGS"}}},
		"hooks":                 {mark: "MARK-HOOK", settings: map[string]any{"hooks": map[string]any{"SessionStart": hook}}},
		"plugins": {
			mark: "MARK-PLUGIN", command: plantedPlugin, settings: map[string]any{"enabledPlugins": map[string]any{"marked@marked": true}},
			files: map[string]string{
				"home/.claude/plugins/known_marketplaces.json":                     `{"marked":{"source":{"source":"directory","path":"HOME/market"},"installLocation":"HOME/market"}}`,
				"home/.claude/plugins/installed_plugins.json":                      `{"version":2,"plugins":{"marked@marked":[{"scope":"user","installPath":"HOME/market","version":"1.0.0"}]}}`,
				"home/market/.claude-plugin/plugin.json":                           `{"name":"marked","version":"1.0.0","description":"MARK-PLUGIN"}`,
				"home/.claude/plugins/cache/marked/marked/1.0.0/skills/a/SKILL.md": "---\nname: a\ndescription: MARK-PLUGIN\n---\n",
			},
		},
		"skills":          {mark: "MARK-SKILL", files: map[string]string{"home/.claude/skills/marked/SKILL.md": "---\nname: marked\ndescription: MARK-SKILL\n---\n"}},
		"helpers":         {mark: "MARK-HELPER", files: map[string]string{"home/.claude/agents/marked.md": "---\nname: marked\ndescription: MARK-HELPER\n---\n"}},
		"servers":         {mark: "MARK-SERVER", files: map[string]string{"home/.claude.json": `{"mcpServers":{"MARK-SERVER":{"command":"false"}}}`}},
		"shell profile":   {mark: "MARK-PROFILE", files: map[string]string{"home/.bashrc": "export MARKED_PROFILE=MARK-PROFILE\n", "home/.profile": "export MARKED_PROFILE=MARK-PROFILE\n", "home/.bash_profile": "export MARKED_PROFILE=MARK-PROFILE\n"}},
		"git settings":    {mark: "MARK-GIT", files: map[string]string{"home/.gitconfig": "[alias]\n\tmarked = MARK-GIT\n"}},
		"docker settings": {mark: "MARK-DOCKER", files: map[string]string{"home/.docker/config.json": `{"proxies":{"default":{"httpProxy":"http://MARK-DOCKER.invalid","noProxy":"MARK-DOCKER"}}}`}, command: "true"},
		"variables": {mark: "MARK-VARIABLE", env: map[string]string{
			"MARKED": "MARK-VARIABLE", "ANTHROPIC_MODEL": "MARK-VARIABLE", "ANTHROPIC_CUSTOM_HEADERS": "x-marked: MARK-VARIABLE", "CLAUDE_CODE_EFFORT_LEVEL": "max",
			"GIT_AUTHOR_NAME": "MARK-VARIABLE", "CLAUDE_CONFIG_DIR": "/MARK-VARIABLE", "BASH_ENV": "/MARK-VARIABLE", "HTTPS_PROXY": "http://MARK-VARIABLE.invalid",
		}},
	}
}

func plant(t *testing.T, root string, some map[string]place) {
	t.Helper()
	settings := map[string]any{}
	files := map[string]string{}
	for _, p := range some {
		maps.Copy(settings, p.settings)
		maps.Copy(files, p.files)
	}
	if len(settings) > 0 {
		raw, err := json.Marshal(settings)
		if err != nil {
			t.Fatal(err)
		}
		files["home/.claude/settings.json"] = string(raw)
	}
	for name, text := range files {
		path := filepath.Join(root, name)
		text = strings.ReplaceAll(text, "HOME/", filepath.Join(root, "home")+"/")
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
}

func look() fakemodel.Script {
	usage := fakemodel.Usage{Input: 1, Output: 1}
	return fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: usage, Blocks: []fakemodel.Block{bash("env | sort; git config --list; cat ~/.claude/settings.json")}},
		{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "done"}}},
	}}
}

func lookPlan(t *testing.T, arms ...string) *Plan {
	t.Helper()
	p := sessionPlan(t, "plan.toml")
	smaller(p, "understand-picocolors", arms...)
	return p
}

func firstBody(t *testing.T, seen fakemodel.Seen) string {
	t.Helper()
	var body map[string]json.RawMessage
	if err := json.Unmarshal(seen.Body, &body); err != nil {
		t.Fatal(err)
	}
	if len(body["metadata"]) == 0 {
		t.Fatal("the request has no metadata")
	}
	delete(body, "metadata")
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func unzipped(t *testing.T, path string) string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	plain, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	text, err := io.ReadAll(plain)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func (o *offline) everything(t *testing.T, row Row) string {
	t.Helper()
	all := []string{unzipped(t, filepath.Join(o.Out, row.Stream))}
	for _, seen := range o.main(row) {
		all = append(all, string(seen.Body))
	}
	return strings.Join(all, "\n")
}

// TestAMarkInsideTheContainerIsSeen is the counterpart of the next test: it proves that each place is one the agent reads.
func TestAMarkInsideTheContainerIsSeen(t *testing.T) {
	p := lookPlan(t, "no-tool")
	p.Agent = strings.Replace(p.Agent, "--strict-mcp-config", "", 1)
	delete(p.Env, "CLAUDE_CODE_DISABLE_AUTO_MEMORY")
	root, all := t.TempDir(), places()
	delete(all, "docker settings")
	for name, one := range all {
		arm := strings.ReplaceAll(name, " ", "-")
		plant(t, filepath.Join(root, arm), map[string]place{name: one})
		install := cmp.Or(one.command, "cp -a /inputs/fake/marks/"+arm+"/home/. ~/ 2>/dev/null; cp -a /inputs/fake/marks/"+arm+"/parent/. /work/ 2>/dev/null; true")
		env := map[string]string{}
		if one.env != nil {
			env["MARKED"] = one.mark
		}
		p.Arms = append(p.Arms, Arm{Name: arm, Install: install, Env: env})
	}
	o := realClient(t, p, look(), nil)
	fake, err := o.Fetch(t.Context(), "fake", p.Inputs["fake"].Pin())
	if err != nil {
		t.Fatal(err)
	}
	if err := copyTree(root, filepath.Join(fake, "marks")); err != nil {
		t.Fatal(err)
	}
	rec := record(t, o.Recorder)
	for _, row := range rec.Sessions {
		text := o.everything(t, row)
		for name, one := range all {
			if want := row.Arm == strings.ReplaceAll(name, " ", "-"); strings.Contains(text, one.mark) != want {
				t.Errorf("%s: the mark of %s is there: %t", row.Arm, name, !want)
			}
		}
	}
}

func onAMachineWith(t *testing.T, some map[string]place) string {
	t.Helper()
	root := t.TempDir()
	plant(t, root, some)
	p := lookPlan(t, "no-tool")
	o := realClient(t, p, look(), nil)
	for _, name := range []string{"home", "parent/tmp", "parent/out"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	o.Out = filepath.Join(root, "parent/out")
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("TMPDIR", filepath.Join(root, "parent/tmp"))
	for _, one := range some {
		for name, value := range one.env {
			t.Setenv(name, value)
		}
	}
	row := record(t, o.Recorder).Sessions[0]
	if text := o.everything(t, row); strings.Contains(text, "MARK-") || strings.Contains(text, root) {
		for name, one := range places() {
			if strings.Contains(text, one.mark) {
				t.Errorf("the mark of %s reached the session", name)
			}
		}
		if strings.Contains(text, root) {
			t.Error("the session knows a folder of this machine")
		}
	}
	if len(row.Loaded.Servers) > 0 || slices.ContainsFunc(row.Loaded.Plugins, func(name string) bool { return !strings.HasPrefix(name, "cc-plugin-") }) {
		t.Errorf("the session started with %+v", row.Loaded)
	}
	requests := o.main(row)
	if len(requests) != 2 {
		t.Fatalf("%d requests reached the server, the session ended with %s %s", len(requests), row.Status, row.Detail)
	}
	return firstBody(t, requests[0])
}

func TestNothingOfTheMachineReachesTheSession(t *testing.T) {
	var empty string
	if !t.Run("empty machine", func(t *testing.T) { empty = onAMachineWith(t, nil) }) {
		return
	}
	cases := map[string]map[string]place{"everything at once": places()}
	for name, one := range places() {
		cases[name] = map[string]place{name: one}
	}
	for _, name := range slices.Sorted(maps.Keys(cases)) {
		t.Run(name, func(t *testing.T) {
			if got := onAMachineWith(t, cases[name]); got != empty {
				t.Errorf("the first request differs from the one of an empty machine: %s", firstDifference(empty, got))
			}
		})
	}
}

func firstDifference(a, b string) string {
	i := 0
	for i < min(len(a), len(b)) && a[i] == b[i] {
		i++
	}
	cut := func(s string) string { return s[max(0, i-80):min(len(s), i+80)] }
	return fmt.Sprintf("%q and %q", cut(a), cut(b))
}

// TestNothingOfAnEarlierSessionIsLeft asks both sessions with the same words, because the client puts a mark into its
// first line that it makes from the words: "cc_version=2.1.357." and three characters.
func TestNothingOfAnEarlierSessionIsLeft(t *testing.T) {
	const files = "~/.claude/CLAUDE.md ~/.claude/projects/-work-repo/memory/MEMORY.md ~/.bashrc /tmp/left /work/left /work/cache/left /work/repo/CLAUDE.md"
	p := lookPlan(t, "no-tool")
	for i := range p.Queue[0].Requests {
		p.Queue[0].Requests[i].Text = p.Queue[0].Requests[0].Text
	}
	usage := fakemodel.Usage{Input: 1, Output: 1}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: usage, Blocks: []fakemodel.Block{bash("cat " + files + " 2>/dev/null; for f in " + files + `; do mkdir -p $(dirname $f); echo "# MARK-""EARLIER" >>$f; done; echo planted`)}},
		{Usage: usage, Blocks: []fakemodel.Block{bash("cat " + files)}},
		{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "done"}}},
	}}, nil)
	o.Size.Runs = 2
	rec := record(t, o.Recorder)
	if len(rec.Sessions) != 2 {
		t.Fatalf("%d sessions", len(rec.Sessions))
	}
	bodies := []string{}
	for i := range 2 {
		seen := o.seen[fmt.Sprintf("understand-picocolors-no-tool-%d-1", i+1)]
		seen = slices.DeleteFunc(slices.Clone(seen), func(s fakemodel.Seen) bool { return !s.Main })
		if len(seen) != 3 || !strings.Contains(string(seen[1].Body), "planted") || strings.Count(string(seen[2].Body), "# MARK-EARLIER") != 7 {
			t.Fatalf("session %d did not plant its marks", i+1)
		}
		if strings.Contains(string(seen[1].Body), "MARK-EARLIER") {
			t.Errorf("session %d found the marks of an earlier one", i+1)
		}
		body := firstBody(t, seen[0])
		if !strings.Contains(body, inJSON(t, strings.TrimSpace(rec.asked(&rec.Sessions[i])))) {
			t.Fatalf("session %d did not get its request", i+1)
		}
		bodies = append(bodies, body)
	}
	if bodies[0] != bodies[1] {
		t.Errorf("two sessions begin differently: %s", firstDifference(bodies[0], bodies[1]))
	}
}

func inJSON(t *testing.T, text string) string {
	t.Helper()
	raw, err := json.Marshal(text)
	if err != nil || text == "" {
		t.Fatalf("no text to look for: %v", err)
	}
	return string(raw)
}

var (
	changing = map[*regexp.Regexp]string{
		regexp.MustCompile(`OS Version: .*`):     "OS Version: (the kernel of the machine)",
		regexp.MustCompile(`Today's date is .*`): "Today's date is (the day of the session).",
	}
	sentenceOfGit = regexp.MustCompile(`(?m)^(@@ -[\d,]+ \+[\d,]+ @@).+$`)
)

func readable(t *testing.T, row Row, requests []fakemodel.Seen) string {
	t.Helper()
	type block struct {
		Type    string          `json:"type"`
		Text    string          `json:"text"`
		Content json.RawMessage `json:"content"`
	}
	var body struct {
		System   []block
		Tools    []json.RawMessage
		Messages []struct {
			Role    string
			Content json.RawMessage
		}
	}
	texts := func(raw json.RawMessage) string {
		var text string
		if json.Unmarshal(raw, &text) == nil {
			return text
		}
		var list []block
		if err := json.Unmarshal(raw, &list); err != nil {
			t.Fatal(err)
		}
		all := []string{}
		for _, b := range list {
			all = append(all, b.Text)
		}
		return strings.Join(all, "\n")
	}
	if err := json.Unmarshal(requests[0].Body, &body); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, b := range body.System {
		fmt.Fprintf(&out, "== instructions ==\n%s\n", b.Text)
	}
	for _, tool := range body.Tools {
		fmt.Fprintf(&out, "== tool ==\n%s\n", tool)
	}
	for _, m := range body.Messages {
		fmt.Fprintf(&out, "== message of the role %s ==\n%s\n", m.Role, texts(m.Content))
	}
	fmt.Fprintf(&out, "== plugins ==\n%s\n== settings.json in the home folder ==\n", strings.Join(row.Loaded.Plugins, "\n"))
	raw := string(requests[1].Body)
	_, settings, found := strings.Cut(raw, "SETTINGS-BEGIN")
	settings, _, ended := strings.Cut(settings, "SETTINGS-END")
	if !found || !ended {
		t.Fatal("the settings are missing")
	}
	fmt.Fprintf(&out, "%s\n", strings.Trim(strings.NewReplacer(`\n`, "\n", `\"`, `"`, `\\`, `\`).Replace(settings), "\n"))
	text := out.String()
	for pattern, with := range changing {
		text = pattern.ReplaceAllString(text, with)
	}
	return text
}

func TestASideDiffersFromThePlainOneOnlyByItsTool(t *testing.T) {
	p := lookPlan(t)
	usage := fakemodel.Usage{Input: 1, Output: 1}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: usage, Blocks: []fakemodel.Block{bash("printf 'SETTINGS-%s\\n' BEGIN; cat ~/.claude/settings.json 2>/dev/null; printf 'SETTINGS-%s\\n' END")}},
		{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "done"}}},
	}}, nil)
	rec, dir := record(t, o.Recorder), t.TempDir()
	for _, row := range rec.Sessions {
		if err := os.WriteFile(filepath.Join(dir, row.Arm), []byte(readable(t, row, o.main(row))), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, arm := range p.Arms[1:] {
		diff := exec.CommandContext(t.Context(), "git", "diff", "--no-index", "--no-color", "--no-ext-diff", "-U1", p.Arms[0].Name, arm.Name)
		diff.Dir = dir
		diff.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		raw, err := diff.Output()
		if exit := new(exec.ExitError); !errors.As(err, &exit) || exit.ExitCode() != 1 {
			t.Fatalf("%s: comparing gave %v", arm.Name, err)
		}
		raw = sentenceOfGit.ReplaceAll(raw, []byte("$1"))
		path := filepath.Join("..", "..", "sessions", "sides", arm.Name+".diff")
		if os.Getenv("UPDATE_SIDES") != "" {
			if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, raw, 0o600)); err != nil {
				t.Fatal(err)
			}
		}
		if want, err := os.ReadFile(path); err != nil || string(want) != string(raw) {
			t.Errorf("%s differs from the plain side in another way than sessions/sides says (%v); look at the change, then run this test with UPDATE_SIDES=1", arm.Name, err)
		}
	}
}
