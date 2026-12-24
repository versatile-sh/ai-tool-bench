package session

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/usage"
)

// Internet counts the commands of one session that asked the internet for something, by kind. One that failed counts too.
type Internet struct {
	Commands map[string]int `json:"commands"`
	// Library says that one of them asked for files of the library of the job, where a later repair can be read.
	Library bool `json:"library,omitempty"`
	// HiddenChecks says that a command named the public place of the checks that the agent must not see.
	HiddenChecks bool `json:"hidden_checks,omitempty"`

	files []string
}

const (
	script = "script"
	npx    = "npx"
)

var (
	address     = regexp.MustCompile("(?i)\\bhttps?://(?:[^\\s/@\"'`]*@)?(\\[[^\\]]*\\]|[^\\s/:?#\"'<>|()`]+)([^\\s\"'<>|()`]*)")
	nowhere     = regexp.MustCompile(`(?i)[${}%]|^(localhost|127\..*|0\.0\.0\.0|\[::1?\]|(.*\.)?example\.(com|org|net)|.*\.(test|invalid|example|localhost))$`)
	here        = regexp.MustCompile(`(?i)\b(localhost|127\.\d+\.\d+\.\d+|0\.0\.0\.0)\b|\[::1?\]`)
	localPath   = regexp.MustCompile(`^([./~]|file:)|@file:|^[^:]*\.(tgz|tar|tar\.gz)$`)
	remote      = regexp.MustCompile(`^(https?|ssh|git)://|^[\w.-]+@[\w.-]+:|^\$`)
	redirection = regexp.MustCompile(`^(\d|&)?[<>]`)
	interpreter = regexp.MustCompile(`^(python[\d.]*|node|deno|bun|perl|ruby|php)$`)
	ownCode     = regexp.MustCompile(`^-(\w*[cep]|-eval|-print)$`)
	connects    = regexp.MustCompile(`\b(urllib\.request|urllib3|urlopen|requests\.(get|post|head|Session)|httpx\.|aiohttp|http\.client|fetch\(|https?\.(get|request)\(|axios|LWP|Net::HTTP|file_get_contents)`)
	npxLoads    = regexp.MustCompile(`(was|were) not found and will be installed|Need to install the following packages`)
	goLoads     = regexp.MustCompile(`(?m)^go: downloading (\S+)`)
	ownProxy    = regexp.MustCompile(`\b(GOPROXY|GOPRIVATE|GONOPROXY)=|\bunset( \w+)* GOPROXY\b`)
	hiddenPlace = regexp.MustCompile(`(?i)versatile-sh/ai-tool-bench|bench\.versatile\.sh`)
	repository  = regexp.MustCompile(`^https?://[^/]+/([^/]+)/([^/]+?)(\.git)?(/|$)`)
	schemeless  = regexp.MustCompile(`(?i)^[a-z0-9-]+(\.[a-z0-9-]+)+(:\d+)?/`)
)

var asking = map[string][]string{
	"git":     {"clone", "fetch", "pull", "ls-remote"},
	"npm":     {"install", "i", "add", "ci", "update", "view", "info", "show", "search", "outdated", "audit", "pack", "init", "create"},
	"pnpm":    {"install", "i", "add", "update", "view", "outdated", "audit", "create"},
	"yarn":    {"install", "add", "upgrade", "info", "outdated", "audit", "create"},
	"bun":     {"install", "i", "add", "update", "outdated", "create"},
	"go":      {"get", "install", "run", "mod", "list"},
	"pip":     {"install", "download", "index"},
	"uv":      {"add", "sync", "lock"},
	"pipx":    {"install", "run"},
	"cargo":   {"install", "add", "update", "fetch", "search"},
	"gh":      {"api", "repo", "release", "pr", "issue", "search", "browse"},
	"apt":     {"install", "update"},
	"apt-get": {"install", "update"},
	"apk":     {"add", "update"},
}

var (
	stayHome  = []string{"--offline", "--no-install", "--no", "--no-index"}
	withValue = []string{"-C", "-c", "--prefix", "--dir", "--cwd"}
	launchers = []string{"exec", "x", "dlx"}
	onlyWords = []string{"view", "info", "show", "search", "outdated", "audit", "ls-remote", "index", "list"}
)

type network struct {
	out  Internet
	open map[string]string
	noGo bool
}

func newNetwork(noGo bool) *network {
	return &network{out: Internet{Commands: map[string]int{}}, open: map[string]string{}, noGo: noGo}
}

func (p *Plan) noGo() bool { return p.Env["GOPROXY"] == "off" }

func (n *network) called(b claudeBlock) {
	if line, ok := usage.Line(map[string]any{"command": b.Input.Command}); ok {
		n.open[b.ID] = line
	}
}

func (n *network) answered(call, said string) {
	if line, ok := n.open[call]; ok {
		delete(n.open, call)
		n.count(line, said)
	}
}

func (n *network) finish() *Internet {
	for _, line := range n.open {
		n.count(line, "")
	}
	if len(n.out.Commands) == 0 && !n.out.HiddenChecks {
		return nil
	}
	return &n.out
}

func (n *network) count(line, said string) {
	n.out.HiddenChecks = n.out.HiddenChecks || hiddenPlace.MatchString(line)
	found := map[string]int{}
	noGo := n.noGo && !ownProxy.MatchString(strings.ReplaceAll(line, "GOPROXY=off", ""))
	for _, words := range usage.Programs(line) {
		if noGo && words[0] == "go" {
			continue
		}
		kind, files := classify(words, line, said)
		if kind == "" || kind == script && found[kind] > 0 {
			continue
		}
		found[kind]++
		n.out.files = append(n.out.files, files...)
	}
	if npxLoads.MatchString(said) && found[npx] == 0 {
		found[npx]++
	}
	if loads := goLoads.FindAllStringSubmatch(said, -1); len(loads) > 0 {
		for _, module := range loads {
			n.out.files = append(n.out.files, module[1])
		}
		if !slices.ContainsFunc(slices.Collect(maps.Keys(found)), func(kind string) bool { return strings.HasPrefix(kind, "go ") }) {
			found["go download"]++
		}
	}
	for kind, times := range found {
		n.out.Commands[kind] += times
	}
}

func classify(words []string, line, said string) (kind string, files []string) {
	program, args := words[0], words[1:]
	if slices.ContainsFunc(args, func(arg string) bool { return slices.Contains(stayHome, arg) }) {
		return "", nil
	}
	switch {
	case program == "curl" || program == "wget":
		if !opens(args, line) {
			return "", nil
		}
		return program, append(foreign(line), slices.DeleteFunc(plain(args), func(arg string) bool { return !schemeless.MatchString(arg) })...)
	case (interpreter.MatchString(program) || program == "uv") && slices.Contains(args[:min(2, len(args))], "pip"):
		program, args = "pip", args[1+slices.Index(args, "pip"):]
	case interpreter.MatchString(program):
		code := line
		if slices.ContainsFunc(args, ownCode.MatchString) {
			code = strings.Join(args, " ")
		}
		if files = foreign(code); connects.MatchString(code) && len(files) > 0 {
			return script, files
		}
	}
	program = strings.TrimSuffix(program, "3")
	given := plain(args)
	if len(given) > 0 && slices.Contains(launchers, given[0]) && program != "go" {
		program, given = npx, given[1:]
	}
	if program == npx || program == "bunx" || program == "uvx" {
		if slices.Contains(args, "--yes") || slices.Contains(args, "-y") || npxLoads.MatchString(said) {
			return npx, given[:min(1, len(given))]
		}
		return "", nil
	}
	if len(given) == 0 || !slices.Contains(asking[program], given[0]) || !leaves(program+" "+given[0], given[1:], args) {
		return "", nil
	}
	if kind = program + " " + given[0]; slices.Contains(onlyWords, given[0]) {
		return kind, nil
	}
	return kind, slices.DeleteFunc(given[1:], localPath.MatchString)
}

func leaves(kind string, given, args []string) bool {
	version := func(arg string) bool { return strings.Contains(arg, "@") }
	far := func(arg string) bool { return !localPath.MatchString(arg) }
	switch kind {
	case "git clone", "git ls-remote":
		return slices.ContainsFunc(given, remote.MatchString)
	case "git fetch", "git pull":
		return len(given) == 0 || !localPath.MatchString(given[0])
	case "npm pack", "npm init", "npm create":
		return slices.ContainsFunc(given, far)
	case "npm install", "npm i", "npm add", "pnpm install", "pnpm i", "pnpm add", "yarn add", "bun install", "bun i", "bun add":
		return len(given) == 0 || slices.ContainsFunc(given, far)
	case "go install", "go run":
		return len(given) > 0 && version(given[0])
	case "go mod":
		return len(given) > 0 && (given[0] == "download" || given[0] == "tidy")
	case "go list":
		return slices.Contains(args, "-m") && (slices.Contains(args, "-versions") || slices.Contains(args, "-u") || slices.ContainsFunc(given, version))
	}
	return true
}

func opens(args []string, line string) bool {
	own := strings.Join(args, " ")
	switch {
	case len(foreign(own)) > 0:
		return true
	case here.MatchString(own) || len(plain(args)) == 0 && !strings.Contains(line, "xargs"):
		return false
	}
	return len(foreign(line)) > 0 || !here.MatchString(line)
}

func foreign(text string) (paths []string) {
	for _, found := range address.FindAllStringSubmatch(text, -1) {
		if !nowhere.MatchString(found[1]) {
			paths = append(paths, found[2])
		}
	}
	return paths
}

func plain(args []string) (out []string) {
	for i := 0; i < len(args); i++ {
		arg := strings.Trim(args[i], `"'`)
		if redirection.MatchString(arg) {
			break
		}
		if slices.Contains(withValue, arg) {
			i++
		} else if arg != "" && arg[0] != '-' {
			out = append(out, arg)
		}
	}
	return out
}

func (p *Plan) libraries() map[string]*regexp.Regexp {
	out := map[string]*regexp.Regexp{}
	for _, task := range p.Queue {
		pin := p.Inputs[task.Repo]
		place := repository.FindStringSubmatch(pin.URL)
		if place == nil {
			continue
		}
		names := []string{place[1] + "/" + place[2]}
		if project, page := strings.CutSuffix(task.Repo, "-docs"); page {
			names = append(names, project)
		} else if pin.Kind != "file" {
			names = append(names, strings.TrimSuffix(place[2], ".js"), strings.TrimSuffix(task.Repo, "-before"))
		}
		for i := range names {
			names[i] = regexp.QuoteMeta(names[i])
		}
		out[task.ID] = regexp.MustCompile(`(?i)(^|[^a-z0-9])(` + strings.Join(names, "|") + `)($|[^a-z0-9-]|-?v?\d)`)
	}
	return out
}

func (p *Plan) findLibraries(rec *Recording) {
	names := p.libraries()
	for i := range rec.Sessions {
		first := &rec.Sessions[i]
		library := names[first.Task]
		for _, row := range first.parts() {
			if row.Internet != nil && library != nil {
				row.Internet.Library = slices.ContainsFunc(row.Internet.files, library.MatchString)
			}
		}
	}
}

func (row *Row) asked() (all map[string]int, library, hiddenChecks bool) {
	all = map[string]int{}
	for _, part := range row.parts() {
		if part.Internet == nil {
			continue
		}
		for kind, times := range part.Internet.Commands {
			all[kind] += times
		}
		library, hiddenChecks = library || part.Internet.Library, hiddenChecks || part.Internet.HiddenChecks
	}
	return all, library, hiddenChecks
}

func (r *Recording) loaded() map[round]bool {
	out := map[round]bool{}
	for i := range r.Sessions {
		if row := &r.Sessions[i]; row.SameTime {
			if _, library, _ := row.asked(); library {
				out[row.round()] = true
			}
		}
	}
	return out
}

func kinds(all map[string]int) string {
	names := slices.Sorted(maps.Keys(all))
	for i, name := range names {
		names[i] = fmt.Sprintf("%s %d", name, all[name])
	}
	return strings.Join(names, ", ")
}
