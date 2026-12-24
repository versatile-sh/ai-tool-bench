package questions

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

var (
	declared = regexp.MustCompile(`^(func|type) (\w+)`)
	shop     = map[string]string{
		"shop/cart.go":       "package shop\ntype Cart struct{}\nfunc Total() { Count(); Count() }\nfunc Count() {}\nfunc Show() { Total() }\n",
		"shop/order.go":      "package shop\ntype Order struct{}\nfunc Place() { Total(); Show() }\nfunc Cancel() { Count() }\nfunc main() { Place() }\n",
		"shop/stock.go":      "package shop\ntype Stock struct{}\nfunc Reserve() { Place() }\nfunc Free() { Cancel(); Place() }\nfunc Audit() { Free(); Reserve() }\n",
		"shop/price.go":      "package shop\ntype Price struct{}\nfunc Round() {}\nfunc Net() { Round() }\nfunc Gross() { Net(); Round() }\nfunc Quote() { Gross() }\n",
		"shop/tax.go":        "package shop\ntype Tax struct{}\nfunc Rate() {}\nfunc Apply() { Rate() }\nfunc Refund() { Rate(); Apply() }\nfunc Report() { Refund() }\n",
		"shop/mail.go":       "package shop\ntype Mail struct{}\nfunc Send() {}\nfunc Notify() { Send() }\nfunc Remind() { Send(); Notify() }\nfunc Daily() { Remind() }\n",
		"shop/gift.go":       "package shop\ntype Gift struct{}\nfunc Wrap() {}\nfunc Pack() { Wrap() }\nfunc Bow() { Wrap(); Pack() }\nfunc Ship() { Bow() }\n",
		"shop/bill.go":       "package shop\ntype Bill struct{}\nfunc Print() {}\nfunc Sheet() { Print() }\nfunc Stamp() { Print(); Sheet() }\nfunc Post() { Stamp() }\n",
		"shop/cart_test.go":  "package shop\ntype Double struct{}\nfunc TestTotal() { Total() }\nfunc Helper() { TestTotal() }\n",
		"shop/other name.go": "package shop\nfunc Hidden() {}\n",
	}
)

type fake struct {
	texts          map[string]string
	through, blind string
}

func (f fake) node(path string, line int) node {
	name := declared.FindStringSubmatch(strings.Split(f.texts[path], "\n")[line])[2]
	at := span{Start: position{Line: line, Character: 5}, End: position{Line: line, Character: 5 + len(name)}}
	return node{Name: name, Kind: functionKind, URI: address(path), Range: at, Selection: at}
}

func (f fake) find(name string) (string, int) {
	for path, text := range f.texts {
		for i, line := range strings.Split(text, "\n") {
			if parts := declared.FindStringSubmatch(line); parts != nil && parts[2] == name {
				return path, i
			}
		}
	}
	return "", 0
}

func (f fake) reply(method string, raw json.RawMessage) any {
	var asked struct {
		Document struct{ URI string } `json:"textDocument"`
		Position position
		Item     node
	}
	if err := json.Unmarshal(raw, &asked); err != nil {
		return err
	}
	path := strings.TrimPrefix(asked.Document.URI, "file://"+work+"/")
	switch method {
	case "textDocument/documentSymbol":
		var out []outline
		for i, line := range strings.Split(f.texts[path], "\n") {
			if parts := declared.FindStringSubmatch(line); parts != nil {
				n := f.node(path, i)
				kind := map[string]int{"func": functionKind, "type": structKind}[parts[1]]
				out = append(out, outline{Name: n.Name, Kind: kind, Range: span{Start: position{Line: i}, End: position{i, len(line)}}, Selection: n.Selection})
			}
		}
		return out
	case "textDocument/prepareCallHierarchy":
		return []node{f.node(path, asked.Position.Line)}
	case "textDocument/definition":
		line := strings.Split(f.texts[path], "\n")[asked.Position.Line]
		name := regexp.MustCompile(`^\w+`).FindString(line[asked.Position.Character:])
		if name == f.through {
			name = "Cart"
		}
		at, row := f.find(name)
		return map[string]any{"uri": address(at), "range": f.node(at, row).Selection}
	case "textDocument/references":
		return f.sites(f.node(path, asked.Position.Line).Name)
	case "callHierarchy/incomingCalls":
		type call struct {
			From   node   `json:"from"`
			Ranges []span `json:"fromRanges"`
		}
		var out []call
		for _, site := range f.sites(asked.Item.Name) {
			if path := strings.TrimPrefix(site.URI, "file://"+work+"/"); path != f.blind {
				out = append(out, call{f.node(path, site.Range.Start.Line), []span{site.Range}})
			}
		}
		return out
	}
	return nil
}

func (f fake) sites(name string) []place {
	var out []place
	for path, text := range f.texts {
		for i, line := range strings.Split(text, "\n") {
			for _, found := range regexp.MustCompile(`[{;(] ?(`+name+`)\b`).FindAllStringSubmatchIndex(line, -1) {
				out = append(out, place{address(path), span{Start: position{i, found[2]}, End: position{i, found[3]}}})
			}
		}
	}
	return out
}

func (f fake) connect(t *testing.T) *server {
	t.Helper()
	toServer, in := io.Pipe()
	fromServer, out := io.Pipe()
	s, back := newServer(in, regexp.MustCompile("")), newServer(out, nil)
	go func() { s.failure = s.listen(fromServer); close(s.ended) }()
	go func() {
		err := each(toServer, func(m message) error {
			if m.ID == nil {
				return nil
			}
			if strings.Contains(string(m.Params), "refuse") {
				return back.write(message{ID: m.ID, Error: &problem{Message: "no"}})
			}
			raw, err := json.Marshal(f.reply(m.Method, m.Params))
			if err != nil {
				return err
			}
			return back.write(message{ID: m.ID, Result: raw})
		})
		_ = out.CloseWithError(err)
	}()
	t.Cleanup(func() { _ = in.Close() })
	return s
}

func asking(t *testing.T, f fake) *asker {
	t.Helper()
	folder := t.TempDir()
	var files []string
	for path, text := range f.texts {
		if err := os.MkdirAll(filepath.Join(folder, filepath.Dir(path)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, path), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if plainPath.MatchString(path) {
			files = append(files, path)
		}
	}
	slices.Sort(files)
	language := Language{ID: "go", Files: `\.go$`, Skip: `^$`, Tests: `_test\.go$`, Joined: "."}
	patterns, err := language.sorter()
	if err != nil {
		t.Fatal(err)
	}
	p := &project{Repository: Repository{Name: "shop"}, Language: language, sorter: patterns, server: f.connect(t), folder: folder, log: io.Discard, texts: map[string][]string{}, known: map[string]called{}}
	if err := p.begin(t.Context(), files); err != nil {
		t.Fatal(err)
	}
	return &asker{project: p, files: files}
}

func (f fake) calling(names ...string) []string {
	var out []string
	for path, text := range f.texts {
		for i, line := range strings.Split(text, "\n") {
			own := declared.FindStringSubmatch(line)
			if own != nil && slices.ContainsFunc(names, func(name string) bool { return own[2] != name && strings.Contains(line, " "+name+"(") }) {
				out = append(out, fmt.Sprintf("%s:%d %s", path, i+1, own[2]))
			}
		}
	}
	slices.Sort(out)
	return out
}

func listed(places []Place) []string {
	var out []string
	for _, p := range places {
		out = append(out, fmt.Sprintf("%s:%d %s", p.File, p.Lines[0], p.Name))
	}
	slices.Sort(out)
	return out
}

func TestSixQuestionsFollowTheRule(t *testing.T) {
	f := fake{texts: shop}
	all, err := asking(t, f).choose(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var ids, files, spots []string
	for _, q := range all {
		ids, spots = append(ids, q.ID), append(spots, q.spots()...)
		name := q.Search[0]
		path, line := f.find(name)
		files = append(files, path)
		if strings.Contains(path, "_test") || name == "main" || !strings.Contains(q.Text, name) || !strings.Contains(q.Lookup, name) {
			t.Errorf("%s asks about %s in %s: %s, %s", q.ID, name, path, q.Text, q.Lookup)
		}
		var want []string
		switch q.Group {
		case where:
			want = []string{fmt.Sprintf("%s:%d ", path, line+1)}
		case callersOf:
			want = f.calling(name)
		case breaksWhen:
			want = slices.DeleteFunc(f.calling(q.Search...), func(place string) bool { return strings.HasSuffix(place, " "+name) })
			if near := f.calling(name); len(q.Search) < 2 || len(want) <= len(near) || len(want) < fewestReached {
				t.Errorf("%s has no second step: %v", q.ID, want)
			}
		}
		if got := listed(q.Answers); !slices.Equal(got, want) {
			t.Errorf("%s: got %v want %v", q.Text, got, want)
		}
		definitions := []string{fmt.Sprintf("%s:%d ", path, line+1)}
		for _, a := range q.Answers {
			definitions = append(definitions, fmt.Sprintf("%s:%d ", a.File, a.Lines[0]))
		}
		if slices.Sort(definitions); q.Group == where && q.Neutral != nil || q.Group != where && !slices.Equal(listed(q.Neutral), definitions) {
			t.Errorf("%s: %v is neither right nor wrong, want %v", q.Text, listed(q.Neutral), definitions)
		}
	}
	if got := strings.Join(ids, " "); got != "shop-where-type shop-where-function shop-callers-1 shop-callers-2 shop-breaks-1 shop-breaks-2" {
		t.Errorf("got %s", got)
	}
	if slices.Sort(files); len(slices.Compact(files)) != 6 {
		t.Errorf("two questions share a file: %v", files)
	}
	if slices.Sort(spots); len(slices.Compact(slices.Clone(spots))) != len(spots) {
		t.Errorf("two questions share an answer: %v", spots)
	}
	again, err := asking(t, f).choose(t.Context())
	if err != nil || fmt.Sprint(again) != fmt.Sprint(all) {
		t.Errorf("a second run asks something else: %v, %v", again, err)
	}
}

func TestACallThatPointsElsewhereIsNoAnswer(t *testing.T) {
	for _, c := range []struct {
		name string
		f    fake
		want int
	}{
		{"plain", fake{texts: shop}, 2},
		{"through an interface", fake{texts: shop, through: "Count"}, 0},
		{"not a call", fake{texts: map[string]string{"a.go": "package a\ntype Cart struct{}\nfunc Count() {}\nfunc One() { Count(1) }\nfunc Two() { One(Count) }\n"}}, 0},
	} {
		a := asking(t, c.f)
		if err := a.index(t.Context()); err != nil {
			t.Fatal(err)
		}
		path, line := c.f.find("Count")
		n := c.f.node(path, line)
		found, err := a.incoming(t.Context(), n)
		if err != nil || len(found.by) != c.want || found.sure != (c.want > 0) {
			t.Errorf("%s: got %d callers, %v, %v", c.name, len(found.by), found.sure, err)
		}
	}
}

func TestWhatBreaksNeedsASecondStepAndNeverTheFunctionItself(t *testing.T) {
	a := asking(t, fake{texts: map[string]string{
		"a.go": "package a\nfunc Ping() { Pong() }\nfunc Pong() { Ping() }\nfunc One() { Ping() }\nfunc Two() { One() }\n",
		"b.go": "package b\nfunc Alone() {}\nfunc First() { Alone() }\nfunc Second() { Alone() }\nfunc Third() { Alone() }\n",
		"c.go": "package c\nfunc Built() {}\nfunc new() { Built() }\nfunc Fourth() { new(); Built() }\nfunc Fifth() { Fourth() }\n",
	}})
	if err := a.index(t.Context()); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"a.go": "[a.go:3 Pong a.go:4 One a.go:5 Two]", "b.go": "none", "c.go": "none"} {
		for _, s := range a.in[path] {
			if !slices.Contains([]string{"Ping", "Alone", "Built"}, s.name) {
				continue
			}
			q, err := a.reached(t.Context(), s)
			got := "none"
			if q != nil {
				got = fmt.Sprint(listed(q.Answers))
			}
			if err != nil || got != want {
				t.Errorf("%s: got %s, %v", s.name, got, err)
			}
		}
	}
}

func TestCodeOfTestsIsNotAskedAbout(t *testing.T) {
	a := asking(t, fake{texts: map[string]string{"a_test.go": "package a\ntype Double struct{}\n"}})
	if _, err := a.choose(t.Context()); err == nil || !strings.Contains(err.Error(), "where-type") {
		t.Errorf("got %v", err)
	}
}

func TestAFileThatTheServerRefusesIsLeftOut(t *testing.T) {
	a := asking(t, fake{texts: map[string]string{"a.go": "package a\ntype Cart struct{}\n", "refuse.go": "package a\ntype Other struct{}\n"}})
	if err := a.index(t.Context()); err != nil || a.names["Cart"] != 1 || a.names["Other"] != 0 {
		t.Errorf("got %v, %v", a.names, err)
	}
	a.files = []string{"refuse.go"}
	if err := a.index(t.Context()); err == nil {
		t.Error("a server that knows nothing was accepted")
	}
}

func TestAskableNames(t *testing.T) {
	for _, c := range []struct {
		owner, name string
		want        bool
	}{{"", "Total", true}, {"Cart", "total", true}, {"", "main", false}, {"Cart", "constructor", false}, {"Cart", "__init__", false}, {"", "of", false}, {"[u8]", "total", false}, {"", "it(\"adds\")", false}} {
		if got := askable(symbol{owner: c.owner, name: c.name}); got != c.want {
			t.Errorf("%s %s: got %v", c.owner, c.name, got)
		}
	}
}

func TestACallInAnotherProjectIsFoundToo(t *testing.T) {
	f := fake{blind: "test/b.ts", texts: map[string]string{
		"a.ts":      "\nfunc Total() {}\nfunc One() { Total() }\n",
		"test/b.ts": "\nfunc Two() { Total(); Total() }\nfunc Three() { Two(Total) }\n{ Total() }\n",
	}}
	a := asking(t, f)
	found, err := a.incoming(t.Context(), f.node("a.ts", 1))
	if err != nil || !found.sure {
		t.Fatalf("got %+v, %v", found, err)
	}
	if got := fmt.Sprint(listed(places(found.by))); got != "[a.ts:3 One test/b.ts:2 Two test/b.ts:4 ]" {
		t.Errorf("got %s", got)
	}
}

func TestAConstantThatHoldsAFunctionIsItsName(t *testing.T) {
	for text, want := range map[string]bool{
		" = () => { total() }": true, ": Handler = async (a, b): Promise<void> => {": true, " = async function () {": true, " = a => a": true,
		" = await total(1)": false, " = (total(1))": false, " = 3": false, " = total(() => 1)": false,
	} {
		if arrow.MatchString(text) != want {
			t.Errorf("%s: got %v", text, !want)
		}
	}
}

func TestTheServerCanRefuseOrEnd(t *testing.T) {
	a := asking(t, fake{texts: shop})
	err := a.ask(t.Context(), "anything", "refuse", nil)
	if refused := refusal(""); err == nil || err.Error() != "anything: no" || fmt.Sprintf("%T", err) != fmt.Sprintf("%T", refused) {
		t.Errorf("got %v", err)
	}
	ended := newServer(io.Discard, nil)
	ended.failure = ended.listen(strings.NewReader("Content-Length: 2\r\n\r\n{}"))
	close(ended.ended)
	if err := ended.ask(t.Context(), "anything", nil, nil); err == nil || !strings.Contains(err.Error(), "ended") {
		t.Errorf("got %v", err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err := newServer(io.Discard, nil).ask(ctx, "anything", nil, nil); err == nil {
		t.Error("a stopped question was answered")
	}
}

func TestTheClientAnswersItsServer(t *testing.T) {
	var out strings.Builder
	s := newServer(&out, regexp.MustCompile(`Found \d+ files`))
	say := func(text string) {
		if err := s.listen(strings.NewReader(fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(text), text))); err != nil {
			t.Fatal(err)
		}
	}
	say(`{"id":7,"method":"workspace/configuration","params":{"items":[{},{}]}}`)
	say(`{"method":"window/logMessage","params":{"message":"Searching for files"}}`)
	select {
	case <-s.calm:
		t.Error("the server is not ready yet")
	default:
	}
	say(`{"method":"window/logMessage","params":{"message":"Found 12 files"}}`)
	if got := out.String(); !strings.Contains(got, `"id":7`) || !strings.Contains(got, `"result":[null,null]`) {
		t.Errorf("got %s", got)
	}
	select {
	case <-s.calm:
	default:
		t.Error("the server said that it is ready and nobody heard it")
	}
}

func TestNamesOfTheLanguages(t *testing.T) {
	for name, want := range map[string]string{"(*Cart).Total": "Total", "Cart.Total": "Total", "Total": "Total", `it("adds") callback`: "", "(Cart[T]).Total": "Total"} {
		if got := bare(name); got != want {
			t.Errorf("%s: got %q", name, got)
		}
	}
	for head, want := range map[string]string{
		"impl Cart": "Cart", "impl<T> fmt::Display for Cart<T>": "Cart", "impl From<Order> for shop::Cart": "Cart", "implement": "",
		"impl<'a> Iterator for &'a Cart": "Cart", "impl<F: Fn(u8) -> u8> Cart<F>": "Cart", "impl Sum for [u8]": "[u8]",
	} {
		if got := implementer(head); got != want {
			t.Errorf("%s: got %q", head, got)
		}
	}
}

func TestALineOfAChainAndAnAttributeBelongToThePlace(t *testing.T) {
	p := &project{texts: map[string][]string{"a.rs": strings.Split("/// Text.\n#[must_use]\npub fn total() {\n  cart\n    .items()\n    .sum()\n}", "\n")}}
	if got, err := p.chain("a.rs", 5); err != nil || fmt.Sprint(got) != "[6 5 4]" {
		t.Errorf("got %v, %v", got, err)
	}
	got, err := p.definition(symbol{path: "a.rs", whole: span{Start: position{Line: 0}}, at: span{Start: position{Line: 2}}})
	if err != nil || fmt.Sprint(got) != "[2 3]" {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestThePrintedItemsAreReadBack(t *testing.T) {
	var out strings.Builder
	if err := Print(&out, []Question{{ID: "a", Group: where, Repository: "shop", Text: "Where?", Lookup: "def 'x'", Search: []string{"x", "y"}, Answers: []Place{{File: "a.go", Lines: []int{3, 4}, Name: "Total"}, {File: "a.go", Lines: []int{9}}}, Neutral: []Place{{File: "b.go", Lines: []int{1}}}}}); err != nil {
		t.Fatal(err)
	}
	var read struct {
		Items []struct {
			ID, Search, Files string
			Answers, Neutral  []map[string]any
		}
	}
	if _, err := toml.Decode(out.String(), &read); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(read.Items); got != "[{a x y 'a.go' [map[file:a.go line:[3 4] name:Total] map[file:a.go line:[9]]] [map[file:b.go line:[1]]]}]" {
		t.Errorf("got %s", got)
	}
}

func TestAPlanNeedsPinnedRepositories(t *testing.T) {
	const language = "[languages.go]\nimage = \"i\"\n[languages.go.settings.deep]\nmore = true\n"
	for name, c := range map[string]struct{ plan, inputs, want string }{
		"right":              {language + "[[repositories]]\nname = \"shop\"\nlanguage = \"go\"\n", "[inputs.shop]\nkind = \"git\"\nurl = \"u\"\ncommit = \"c\"\n", ""},
		"unknown key":        {language + "[[repositories]]\nname = \"shop\"\nlanguage = \"go\"\nother = 1\n", "[inputs.shop]\nkind = \"git\"\n", "unknown key"},
		"unknown language":   {language + "[[repositories]]\nname = \"shop\"\nlanguage = \"ada\"\n", "[inputs.shop]\nkind = \"git\"\n", "known language"},
		"unknown repository": {language + "[[repositories]]\nname = \"shop\"\nlanguage = \"go\"\n", "[inputs.cart]\nkind = \"git\"\n", "git input"},
		"empty":              {language, "", "no repositories"},
	} {
		folder := t.TempDir()
		for file, text := range map[string]string{"questions.toml": c.plan, "case.toml": c.inputs} {
			if err := os.WriteFile(filepath.Join(folder, file), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		p, err := Read(folder)
		if c.want == "" && (err != nil || p.Repositories[0].source.Commit != "c") || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %+v, %v", name, p, err)
		}
	}
}
