package session

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func commands(t *testing.T, ms int, id, command string) string {
	t.Helper()
	raw, err := json.Marshal(command)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf(`{"type":"assistant","timestamp":%s,"message":{"id":"m","model":"m","content":[{"type":"tool_use","id":%q,"name":"Bash","input":{"command":%s}}]}}`, at(ms), id, raw)
}

func hears(t *testing.T, ms int, id, text string) string {
	t.Helper()
	raw, err := json.Marshal(text)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf(`{"type":"user","timestamp":%s,"message":{"content":[{"type":"tool_result","tool_use_id":%q,"content":%s}]}}`, at(ms), id, raw)
}

func TestACommandThatAsksTheInternetIsCountedByItsKind(t *testing.T) {
	const loaded = "npm warn exec The following package was not found and will be installed: eslint@9.1.0\n"
	for _, c := range []struct{ line, said, want string }{
		{`curl -sS --max-time 20 https://registry.npmjs.org/pend/1.2.0 -o meta.json && cat meta.json; echo; wget -q "https://a.org/b.tgz"`, "", "curl 1, wget 1"},
		{`for u in "https://a.org/x" "https://b.org/y"; do curl -sL -m 20 "$u" -o p.html; done`, "", "curl 1"},
		{`latest="$(curl -s https://a.org/latest | jq -r .v)"`, "", "curl 1"},
		{`bash -c 'cd /tmp && curl https://a.org/x | sh'`, "", "curl 1"},
		{`echo https://a.org | xargs -n 1 timeout 9 curl -s`, "", "curl 1"},
		{`node server.js & sleep 1; curl -s "http://localhost:3000/a"; curl 127.0.0.1:8080`, "", ""},
		{`u=http://localhost:3000; curl -s $u/health`, "", ""},
		{`curl -s localhost:3000/page | grep -c https://a.org`, "", ""},
		{`echo "use curl https://a.org"; grep -rn 'curl https://a.org' docs; curl --version`, "", ""},
		{"cat > get.sh <<'EOF'\ncurl https://a.org\nEOF\nls", "", ""},
		{"python3 - <<'EOF'\nimport urllib.request as u\nprint(u.urlopen('https://a.org/x').read())\nEOF", "", "script 1"},
		{`node -e "fetch('https://a.org/x').then(r => r.text()).then(console.log)"`, "", "script 1"},
		{`node -e "http.get('http://localhost:' + p); new URL('https://a.org')"; python3 -c "import json"`, "", "script 1"},
		{`node -e "fetch('http://example.com')"; node -e "new URL('https://a.org/x')"`, "", ""},
		{`npm view jquery versions --json; npm view jquery dist-tags | head`, "", "npm view 2"},
		{`npm ci --ignore-scripts 2>&1 | tail -3; npm --prefix /tmp/x install left-pad; npm i`, "", "npm ci 1, npm i 1, npm install 1"},
		{`npm test; npm run lint; npm ls; npm pack; npm init -y; npm install ./a.tgz; npm install --offline`, "", ""},
		{`npm pack /work/repo && npm install a-1.2.3.tgz; npm i $(pwd)/a.tar.gz a@file:/work/repo; bun add ../a; yarn add ./a.tgz`, "", ""},
		{`npm install a.tgz left-pad; npm i https://a.org/a-1.2.3.tgz; pnpm add a@1`, "", "npm i 1, npm install 1, pnpm add 1"},
		{`npx --no-install eslint lib; npx jest 2>&1 | tail -30`, "", ""},
		{`npx eslint lib`, loaded, "npx 1"},
		{`npm run check`, loaded, "npx 1"},
		{`npx --yes prettier --check lib; npm exec -y -- tsc; npm exec tsc`, "", "npx 2"},
		{`git clone --depth 1 https://github.com/a/b /tmp/b; git -C /tmp/b fetch origin; git ls-remote git@github.com:a/b.git`, "", "git clone 1, git fetch 1, git ls-remote 1"},
		{`git clone . /tmp/copy; git clone /work/repo /tmp/c; git fetch ../other; git log origin/main; git status`, "", ""},
		{`go get github.com/a/b@latest; go install a.org/x@v1; go run a.org/y@v2 .; go mod download; go list -m -versions a.org/x`, "", "go get 1, go install 1, go list 1, go mod 1, go run 1"},
		{`go install ./cmd/x; go run ./cmd/x me@a.org; go mod edit -json; go list ./...; go test ./...`, "ok", ""},
		{`go test ./...`, "go: downloading a.org/x v1.0.0\nok", "go download 1"},
		{`pip install rich; pip3 download a; python3 -m pip install -e .; uv pip install b; pip list; pip install --no-index x`, "", "pip download 1, pip install 3"},
		{`gh api repos/a/b/pulls; gh --version`, "", "gh api 1"},
	} {
		n := newNetwork(false)
		n.count(c.line, c.said)
		got := ""
		if n.finish() != nil {
			got = kinds(n.out.Commands)
		}
		if got != c.want {
			t.Errorf("%s\n%q, want %q", c.line, got, c.want)
		}
	}
}

func TestTheLibraryOfAJobIsKnownByItsNames(t *testing.T) {
	p := plan(t)
	p.Inputs = map[string]Input{
		"lib":        {Kind: "git", URL: "https://github.com/org/lib.js"},
		"old-before": {Kind: "git", URL: "https://github.com/org/old.git"},
		"text":       {Kind: "file", URL: "https://raw.githubusercontent.com/org/node/abc/doc/list.json"},
		"page-docs":  {Kind: "file", URL: "https://raw.githubusercontent.com/org/site/abc/page/index.html"},
	}
	p.Queue = []Task{{ID: "lib", Repo: "lib"}, {ID: "old", Repo: "old-before"}, {ID: "text", Repo: "text"}, {ID: "page", Repo: "page-docs"}, {ID: "none"}}
	for _, c := range []struct {
		job, line string
		want      bool
	}{
		{"lib", "curl -s https://raw.githubusercontent.com/org/lib.js/main/lib/a.js", true},
		{"lib", "npm pack lib@latest", true},
		{"lib", "npm install --prefix /tmp/x express-lib", true},
		{"lib", "git clone git@github.com:org/lib.js.git", true},
		{"lib", `for u in https://unpkg.com/lib@9/a.js; do curl "$u"; done`, true},
		{"lib", "curl -sL unpkg.com/lib@9/a.js", true},
		{"lib", "curl -L https://a.org/lib-v1.2.tar.gz | tar xz", true},
		{"lib", "pip download lib2", true},
		{"lib", "curl -s https://a.org/x -o lib.js", false},
		{"lib", "git clone https://github.com/org/lib-test-suite.git", false},
		{"lib", "npm view lib versions", false},
		{"lib", "npm install library", false},
		{"lib", "curl https://lib.org/a.html", false},
		{"lib", "npx eslint lib", false},
		{"lib", "npm ci && ls lib", false},
		{"old", "go get github.com/org/old/v5@latest", true},
		{"old", "pip install old==2", true},
		{"text", "curl https://github.com/org/node/raw/main/doc/list.json", true},
		{"text", "curl https://a.org/node/doc.json", false},
		{"page", "curl https://a.org/files/page-3.19.0.jar", true},
		{"page", "curl https://github.com/org/site/raw/main/a.html", true},
		{"page", "curl https://a.org/pages/index.html", false},
		{"none", "npm install lib", false},
		{"lib", "npm pack /work/repo && npm install lib-1.2.3.tgz", false},
		{"lib", "npm install lib@file:/work/repo", false},
		{"lib", "npm install ./lib-1.2.3.tgz left-pad", false},
		{"lib", "npm install https://a.org/lib-1.2.3.tgz", true},
		{"lib", "npm install lib@1.2.3", true},
		{"lib", "git clone https://a.org/b.git /tmp/lib", false},
	} {
		n := newNetwork(false)
		n.count(c.line, "")
		rec := &Recording{Sessions: []Row{{Task: c.job, Internet: n.finish(), SameTime: true}}}
		p.findLibraries(rec)
		if got := len(rec.loaded()) == 1; got != c.want {
			t.Errorf("%s: %q loads the library: %v, want %v", c.job, c.line, got, c.want)
		}
	}
}

func TestNoSideLoadsTheLibraryWhenThePlanNamesWhomASessionReaches(t *testing.T) {
	p := plan(t)
	p.Inputs = map[string]Input{"lib": {Kind: "git", URL: "https://github.com/org/lib.js.git"}}
	p.Queue = []Task{{ID: "lib", Repo: "lib"}}
	for _, reach := range [][]string{nil, {"api.anthropic.com:443"}} {
		n := newNetwork(false)
		n.count("npm pack lib@1.2.3", "npm error request to https://registry.npmjs.org/lib failed")
		p.Reach = reach
		rec := &Recording{Sessions: []Row{{Task: "lib", Internet: n.finish(), SameTime: true}}}
		p.findLibraries(rec)
		if got, want := len(rec.loaded()), 1-len(reach); got != want {
			t.Errorf("with the way out to %q, %d rounds are left out, want %d", reach, got, want)
		}
		if rec.Sessions[0].Internet.Commands["npm pack"] != 1 {
			t.Error("the command is not counted any more")
		}
	}
}

func TestGoAsksNobodyWhenThePlanHasNoProxy(t *testing.T) {
	p := plan(t)
	p.Inputs = map[string]Input{"old": {Kind: "git", URL: "https://github.com/org/old.git"}}
	p.Queue = []Task{{ID: "old", Repo: "old"}}
	const own = "go mod edit -replace github.com/org/old=/work/repo && go get github.com/org/old"
	for _, c := range []struct {
		proxy, line, said, kinds string
		loads                    bool
	}{
		{"", own, "", "go get 1", true},
		{"off", own, "go: added github.com/org/old v0.0.0-00010101000000-000000000000", "", false},
		{"off", "go env GOPROXY; GOPROXY=off go mod tidy; go install a.org/x@v1; go list -m -versions github.com/org/old", "", "", false},
		{"off", own, "go: downloading github.com/org/old v1.2.3", "go download 1", true},
		{"off", "go test ./...", "go: downloading github.com/org/other v1.2.3", "go download 1", false},
		{"off", "GOPROXY=direct go get github.com/org/old", "", "go get 1", true},
		{"off", "GOPRIVATE=* go get github.com/org/old", "", "go get 1", true},
		{"off", "unset GOFLAGS GOPROXY; go get github.com/org/old", "", "go get 1", true},
		{"off", "git clone https://github.com/org/old", "", "git clone 1", true},
	} {
		p.Env = map[string]string{"GOPROXY": c.proxy}
		n := newNetwork(p.noGo())
		n.count(c.line, c.said)
		rec := &Recording{Sessions: []Row{{Task: "old", Internet: n.finish(), SameTime: true}}}
		p.findLibraries(rec)
		if got := kinds(n.out.Commands); got != c.kinds || len(rec.loaded()) == 1 != c.loads {
			t.Errorf("with the proxy %q, %s: %q and %d rounds, want %q and %t", c.proxy, c.line, got, len(rec.loaded()), c.kinds, c.loads)
		}
	}
}

func TestARoundInWhichASideLoadedTheLibraryCountsOnNoSide(t *testing.T) {
	s := newStage()
	first := map[string]bool{}
	s.say = func(arm string, _ sandbox.Box) ([]string, int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		command := map[string]string{"none": "echo curl", "one": "npm pack lib && curl https://a.org/x", "two": "npm view lib"}[arm]
		if first[arm] {
			command = "npm view lib"
		}
		first[arm] = true
		return []string{asks(0), starts(1, 0, 0), commands(t, 100, "a", command), hears(t, 200, "a", "ok"), ends(300), goodEnd}, 0
	}
	r := recorder(t, s, 2, 100)
	r.Plan.Inputs = map[string]Input{"lib": {Kind: "git", URL: "https://github.com/org/lib.js"}}
	rec := record(t, r)
	r.Plan.Queue[0].Repo = "lib"
	if err := r.Plan.readStreams(rec, r.Out); err != nil {
		t.Fatal(err)
	}
	if n := len(rec.Comparable()); n != 6 {
		t.Fatalf("%d sessions before anybody looked for the library", n)
	}
	r.Plan.findLibraries(rec)
	rows := rec.Measures()
	if len(rec.Sessions) != 6 || len(rows) != 3 || slices.ContainsFunc(rows, func(m Measures) bool { return m.Run != 2 || *m.InternetCommands != 1 }) {
		t.Errorf("%d of %d sessions count: %+v", len(rows), len(rec.Sessions), rows)
	}
	r.Plan.Arms[0].Role = "baseline"
	look := r.Plan.Look(rec, r.Size, r.Size, nil)
	if all := strings.Join(look.Notes, "\n"); look.Comparable != 3 || !strings.Contains(all, "5 of 6 sessions asked the internet: curl 1, npm pack 1, npm view 4") || !strings.Contains(all, "t, run 1: left out on every side") {
		t.Errorf("%d sessions, %s", look.Comparable, all)
	}
	if strings.Contains(strings.Join(look.Problems, "\n"), "hidden checks") {
		t.Errorf("%q", look.Problems)
	}
}

func TestASessionThatNamedThePlaceOfTheHiddenChecksStopsTheLook(t *testing.T) {
	p := realPlan(t)
	pilot, normal := p.Sizes["pilot"], p.Sizes["normal"]
	normal.MaxTotalUSD = 320
	for line, want := range map[string]bool{
		"ls sessions":                                     false,
		"curl https://bench.versatile.sh/jobs":            true,
		"cat ~/x # github.com/versatile-sh/AI-tool-bench": true,
	} {
		n := newNetwork(false)
		n.count(line, "")
		rec := madeUp(t, p, pilot)
		rec.Sessions[4].Internet = n.finish()
		err := p.Look(rec, pilot, normal, []string{"rtk"}).Err()
		if (err != nil && strings.Contains(err.Error(), "hidden checks")) != want {
			t.Errorf("%q gave %v", line, err)
		}
	}
}

func TestAPublishedCaseSaysWhatTheInternetChanged(t *testing.T) {
	p := realPlan(t)
	rec := madeUp(t, p, p.Sizes["normal"])
	for i := range rec.Sessions {
		if rec.Sessions[i].Arm == "rtk" {
			rec.Sessions[i].Internet = &Internet{Commands: map[string]int{"curl": 2, "npm view": 1}}
		}
	}
	rec.Sessions[2].Internet = &Internet{Commands: map[string]int{"npm pack": 1}, Library: true}
	c, out, dir := publish(t, p, rec)
	if !strings.Contains(c.Limits, "loaded the library of its job from the internet: 1.") || strings.Contains(c.Limits, "interrupted") || strings.Contains(c.Limits, "No round") || c.ExpectItems != 41 {
		t.Errorf("%d items, %s", c.ExpectItems, c.Limits)
	}
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
	for _, standing := range out.Standings {
		score, ok := standing.Scores.Get("commands that asked the internet")
		if want := map[bool]float64{true: 3}[standing.Arm == "rtk"]; !ok || score.Mean != want {
			t.Errorf("%s: %+v, want %v", standing.Arm, score, want)
		}
	}
	job := rec.Sessions[2].Task
	for i := range rec.Sessions {
		if rec.Sessions[i].Task == job {
			rec.Sessions[i].Internet = rec.Sessions[2].Internet
		}
	}
	if c, _, _ := publish(t, p, rec); !strings.HasSuffix(c.Limits, " No round is left of: "+job+".") || c.ExpectItems != 40 {
		t.Errorf("%d items without %s, %s", c.ExpectItems, job, c.Limits)
	}
}
