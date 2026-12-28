package mapdoor

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func door(t *testing.T, ran *[][]string) *Door {
	t.Helper()
	tool := Tool{
		Asks:  []string{"callers", "chain", "tests"},
		Make:  [][]string{{"extract", "."}, {"cluster-only", "."}},
		Run:   []string{"{docker}", "run", "--volume", "{project}:{project}:ro", "--workdir", "{here}", "py@sha256:0", "tool"},
		Proof: "graph.json", MakeSeconds: 5, AskSeconds: 5,
	}
	d := &Door{Tool: tool, Unit: "/unit", User: "1:1", Project: "/host/one", Inside: "/work", Map: t.TempDir()}
	d.start = func(_ context.Context, argv []string, out, _ io.Writer) (int, error) {
		*ran = append(*ran, argv)
		_, err := io.WriteString(out, "answer\n")
		return 0, err
	}
	return d
}

func TestAQuestionRunsWithTheProjectOfTheDoor(t *testing.T) {
	var ran [][]string
	reply := door(t, &ran).Answer(t.Context(), Request{Here: "/work/sub", Words: []string{"callers", "Run", "--depth", "2"}})
	want := []string{"docker", "exec", "--workdir", "/work/sub", "", "tool",
		"callers", "Run", "--depth", "2"}
	if reply.Code != 0 || string(reply.Out) != "answer\n" || len(ran) != 1 || !slices.Equal(ran[0], want) {
		t.Fatalf("reply %+v, ran %v", reply, ran)
	}
}

func TestTheMountsAreTakenFromTheDoor(t *testing.T) {
	var ran [][]string
	d := door(t, &ran)
	flags, _, err := d.template()
	want := []string{"docker", "run", "--volume", "/host/one:/work:ro", "--workdir", "/work"}
	if got := d.fill(flags, d.Inside, 5); err != nil || !slices.Equal(got, want) {
		t.Fatalf("%v %v", got, err)
	}
	d.Project = "/host/a:b"
	if _, _, err := d.template(); err == nil {
		t.Fatal("a path with a colon")
	}
}

func TestAMountThatIsNotThereIsRefused(t *testing.T) {
	var ran [][]string
	d := door(t, &ran)
	d.Project = filepath.Join(t.TempDir(), "gone")
	if err := d.Open(t.Context()); err == nil || !strings.Contains(err.Error(), "cannot mount") {
		t.Fatal(err)
	}
}

func TestNothingElseRuns(t *testing.T) {
	for name, r := range map[string]Request{
		"another project":           {Here: "/other", Words: []string{"callers", "Run"}},
		"a neighbour of it":         {Here: "/work-two", Words: []string{"callers", "Run"}},
		"out through the folder":    {Here: "/work/../other", Words: []string{"callers", "Run"}},
		"another command":           {Words: []string{"install"}},
		"a shell":                   {Words: []string{"sh", "-c", "id"}},
		"making by words":           {Words: []string{"extract", "."}},
		"a step that is not there":  {Make: 3},
		"a step before the first":   {Make: -1},
		"a step with words":         {Make: 1, Words: []string{"/other"}},
		"a step in another folder":  {Make: 1, Here: "/other"},
		"an absolute path":          {Words: []string{"tests", "/etc/passwd"}},
		"a path that climbs":        {Words: []string{"tests", "a/../../x"}},
		"another graph":             {Words: []string{"callers", "Run", "--graph=/other/graph.json"}},
		"an option hiding as count": {Words: []string{"callers", "--depth", "--graph"}},
		"no words":                  {},
	} {
		var ran [][]string
		if reply := door(t, &ran).Answer(t.Context(), r); reply.Code != refusedCode || len(ran) != 0 {
			t.Errorf("%s: code %d, ran %v", name, reply.Code, ran)
		}
	}
}

func TestTheProofComesAfterTheLastStepAndNeverThroughALink(t *testing.T) {
	var ran [][]string
	d := door(t, &ran)
	if err := os.WriteFile(filepath.Join(d.Map, "graph.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if first, last := d.Answer(t.Context(), Request{Make: 1}), d.Answer(t.Context(), Request{Make: 2}); first.Proof != nil ||
		string(last.Proof) != "{}" {
		t.Fatalf("first %q, last %q", first.Proof, last.Proof)
	}
	linked := door(t, &ran)
	if err := os.Symlink("/etc/hostname", filepath.Join(linked.Map, "graph.json")); err != nil {
		t.Fatal(err)
	}
	if reply := linked.Answer(t.Context(), Request{Make: 2}); reply.Code != refusedCode || reply.Proof != nil {
		t.Fatalf("a link gave %+v", reply)
	}
}

func TestTheSocketRefusesWhatItDoesNotKnow(t *testing.T) {
	var ran [][]string
	d := door(t, &ran)
	t.Chdir(t.TempDir())
	l, err := Listen(t.Context(), "s")
	if err != nil {
		t.Fatal(err)
	}
	served := make(chan error, 1)
	go func() { served <- d.Serve(t.Context(), l) }()
	ask := func(said string) Reply {
		conn, err := net.Dial("unix", l.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = conn.Close() }()
		if _, err := io.WriteString(conn, said); err != nil {
			t.Fatal(err)
		}
		var reply Reply
		if err := json.NewDecoder(conn).Decode(&reply); err != nil {
			t.Fatal(err)
		}
		return reply
	}
	for _, said := range []string{`{"words":["callers"],"volume":"/:/x"}`, `{"container":"other"}`, "no json",
		`{"words":["callers","` + strings.Repeat("a", mostRequest) + `"]}`} {
		if reply := ask(said); reply.Code != refusedCode {
			t.Errorf("%.40s: %+v", said, reply)
		}
	}
	if reply := ask(`{"words":["callers","Run"]}`); reply.Code != 0 || len(ran) != 1 {
		t.Errorf("a question: %+v", reply)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-served; err != nil {
		t.Fatal(err)
	}
}
