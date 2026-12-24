package inputs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func recipe(t *testing.T, body, run string) result.Ordered[result.Input] {
	t.Helper()
	if err := sandbox.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	word, _ := serve(t, []byte(body))
	return result.Ordered[result.Input]{
		{Key: "word", Value: word},
		{Key: "twice", Value: result.Input{Kind: "made", From: []string{"word"}, Run: run}},
		{Key: "more", Value: result.Input{Kind: "made", From: []string{"twice"}, Run: "wc -c $INPUT_TWICE/out | tee /work/size"}},
	}
}

const twice = "mkdir sub; cat $INPUT_WORD/word $INPUT_WORD/word > out; echo done"

func TestAMadeInputIsBuiltOnceForEachCopy(t *testing.T) {
	cacheIn(t, t.TempDir())
	specs := recipe(t, "word", twice)
	copies, err := All(t.Context(), specs)
	if err != nil {
		t.Fatal(err)
	}
	for _, folders := range []map[string]string{copies.First, copies.Second} {
		out, err := os.ReadFile(filepath.Join(folders["twice"], "out"))
		size, err2 := os.ReadFile(filepath.Join(folders["more"], "size"))
		if err != nil || err2 != nil || string(out) != "wordword" || !strings.HasPrefix(string(size), "8 ") {
			t.Errorf("got %q and %q, %v, %v", out, size, err, err2)
		}
		info, err := os.Stat(filepath.Join(folders["twice"], "sub"))
		if err != nil || info.Mode().Perm() != 0o755 || !info.ModTime().Equal(moment) {
			t.Errorf("got %v, %v", info, err)
		}
	}
	if copies.First["twice"] == copies.Second["twice"] {
		t.Error("both copies are the same folder")
	}
	if made, _ := copies.Made.Get("twice"); made.Files != 1 || made.Bytes != 8 || len(copies.Made) != 2 {
		t.Errorf("got %+v", copies.Made)
	}
	mark := filepath.Join(copies.First["twice"], "mark")
	if err := os.WriteFile(mark, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := All(t.Context(), specs); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Error("the same input was made again")
	}
}

func TestAChangedSourceOrCommandMakesAnotherInput(t *testing.T) {
	cacheIn(t, t.TempDir())
	seen := map[string]bool{}
	for _, c := range [][2]string{{"word", twice}, {"other", twice}, {"word", twice + "; echo more"}} {
		copies, err := All(t.Context(), recipe(t, c[0], c[1])[:2])
		if err != nil {
			t.Fatal(err)
		}
		seen[copies.First["twice"]] = true
	}
	if len(seen) != 3 {
		t.Errorf("three recipes gave %d folders", len(seen))
	}
}

func TestAnInputThatIsNotMadeTheSameTwiceIsRefused(t *testing.T) {
	cacheIn(t, t.TempDir())
	for run, want := range map[string]string{
		"od -An -tx1 -N16 /dev/urandom": "not deterministic",
		"echo the reason; exit 3":       "failed (exit 3): the reason",
	} {
		if _, err := All(t.Context(), recipe(t, "word", run)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", run, err, want)
		}
	}
	left, err := filepath.Glob(filepath.Join(chosen, layout, "twice-*.partial"))
	if err != nil || len(left) > 0 {
		t.Errorf("a failed build left %v, %v", left, err)
	}
}
