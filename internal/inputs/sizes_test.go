package inputs

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

var update = flag.Bool("update", false, "measure the downloads that are on this computer and write sizes.json; read the difference before you commit it")

func ofEachCase(t *testing.T, root string) (lists []result.Ordered[result.Input]) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root, "cases", "*", "case.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		c, err := manifest.Load(filepath.Dir(file))
		if err != nil {
			t.Fatal(err)
		}
		if !c.Draft {
			lists = append(lists, c.Inputs)
		}
	}
	return lists
}

func ofEachPlan(t *testing.T, root string) (lists []result.Ordered[result.Input]) {
	t.Helper()
	some, err := filepath.Glob(filepath.Join(root, "sessions", "*.toml"))
	more, err2 := filepath.Glob(filepath.Join(root, "sessions", "*", "plan.toml"))
	skills, err3 := filepath.Glob(filepath.Join(root, "sessions", "*", "*", "plan.toml"))
	if err != nil || err2 != nil || err3 != nil {
		t.Fatal(err, err2, err3)
	}
	for _, file := range slices.Concat(some, more, skills) {
		var plan struct{ Inputs map[string]result.Input }
		if _, err := toml.DecodeFile(file, &plan); err != nil {
			t.Fatal(err)
		}
		list := result.Ordered[result.Input]{}
		for _, name := range slices.Sorted(maps.Keys(plan.Inputs)) {
			list.Set(name, plan.Inputs[name])
		}
		lists = append(lists, list)
	}
	return lists
}

func TestEveryDownloadOfATestHasASize(t *testing.T) {
	root, err := repo.Root()
	if err != nil {
		t.Fatal(err)
	}
	known, file := map[string]int64{}, filepath.Join(root, "internal", "inputs", "sizes.json")
	raw, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(raw, &known)
	}
	if err != nil {
		t.Fatal(err)
	}
	cases := ofEachCase(t, root)
	if *update {
		known = measured(t, known, slices.Concat(cases, ofEachPlan(t, root)))
		raw, err := json.MarshalIndent(known, "", "\t")
		if err == nil {
			err = os.WriteFile(file, append(raw, '\n'), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]bool{}
	for _, list := range cases {
		for _, e := range list {
			name := sized(e.Key, e.Value)
			seen[name] = true
			if known[name] <= 0 {
				t.Errorf("nobody measured %s; run its test, and then: go test ./internal/inputs -run Size -update", name)
			}
		}
	}
	if len(seen) < 80 {
		t.Errorf("only %d downloads were looked at", len(seen))
	}
}

func measured(t *testing.T, known map[string]int64, lists []result.Ordered[result.Input]) map[string]int64 {
	t.Helper()
	found := map[string]int64{}
	for _, list := range lists {
		for _, e := range list {
			name := sized(e.Key, e.Value)
			if known[name] > 0 {
				found[name] = known[name]
				continue
			}
			if here(list, e.Key) == 0 {
				continue
			}
			copies := Copies{First: map[string]string{}}
			var err error
			if e.Value.Kind == made {
				copies, err = All(t.Context(), list)
			} else {
				copies.First[e.Key], err = Fetch(t.Context(), e.Key, e.Value)
			}
			if err == nil {
				found[name], err = weigh(copies.First[e.Key])
			}
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	return found
}

// A pack of git can differ a little between two servers, and a file never does.
func TestASizeIsWhatTheDiskHolds(t *testing.T) {
	if testing.Short() {
		t.Skip("looks at every file of every download")
	}
	root, err := repo.Root()
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]int64{}
	if err := json.Unmarshal(sizes, &known); err != nil {
		t.Fatal(err)
	}
	for _, list := range slices.Concat(ofEachCase(t, root), ofEachPlan(t, root)) {
		for _, e := range list {
			said, measured := known[sized(e.Key, e.Value)]
			if e.Value.Kind == made || !measured || !Here(e.Key, e.Value) {
				continue
			}
			dir, err := place(e.Key, e.Value)
			if err != nil {
				t.Fatal(err)
			}
			got, err := weigh(dir)
			if err == nil && e.Value.Kind == "git" {
				got -= spare(t, dir)
			}
			if err != nil || got > said+said/10+diskBlock || got < said-said/10-diskBlock {
				t.Errorf("%s takes %d bytes, and sizes.json says %d, %v", e.Key, got, said, err)
			}
		}
	}
}

func spare(t *testing.T, dir string) (bytes int64) {
	t.Helper()
	lists, err := filepath.Glob(filepath.Join(dir, ".git", "objects", "pack", "*.idx"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, list := range lists {
		objects := objectsOf(t, list)
		if !seen[objects] {
			seen[objects] = true
			continue
		}
		files, err := filepath.Glob(strings.TrimSuffix(list, "idx") + "*")
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			size, err := weigh(file)
			if err != nil {
				t.Fatal(err)
			}
			bytes += size
		}
	}
	return bytes
}

func objectsOf(t *testing.T, list string) string {
	t.Helper()
	const names, name = 8 + 256*4, 20
	raw, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < names || !strings.HasPrefix(string(raw), "\xfftOc\x00\x00\x00\x02") {
		t.Fatalf("%s is no list of a pack that we know", list)
	}
	end := names + name*int(binary.BigEndian.Uint32(raw[names-4:]))
	if len(raw) < end {
		t.Fatalf("%s ends too early", list)
	}
	return string(raw[names:end])
}

func TestOnlyAPackThatAddsNothingIsLeftOut(t *testing.T) {
	dir := t.TempDir()
	packs := filepath.Join(dir, ".git", "objects", "pack")
	if err := os.MkdirAll(packs, 0o755); err != nil {
		t.Fatal(err)
	}
	pack := func(name, object string) {
		list := append([]byte("\xfftOc\x00\x00\x00\x02"), make([]byte, 255*4)...)
		list = append(binary.BigEndian.AppendUint32(list, 1), strings.Repeat(object, 20)...)
		for kind, content := range map[string][]byte{"idx": append(list, name...), "pack": []byte(name)} {
			if err := os.WriteFile(filepath.Join(packs, "pack-"+name+"."+kind), content, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	pack("1", "a")
	pack("2", "b")
	if got := spare(t, dir); got != 0 {
		t.Errorf("two packs with other objects have %d bytes twice", got)
	}
	pack("3", "a")
	if got := spare(t, dir); got != 2*diskBlock {
		t.Errorf("a pack and its list of one block each are there twice: %d bytes", got)
	}
}

func TestAFolderIsWeighedInWholeBlocks(t *testing.T) {
	dir := t.TempDir()
	for name, size := range map[string]int{"empty": 0, "one": 1, "full": diskBlock, "more": diskBlock + 1} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.Repeat("x", size)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("one", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if got, err := weigh(dir); err != nil || got != 6*diskBlock {
		t.Errorf("a folder, a link and files of 0, 1, 1 and 2 blocks take %d bytes, %v", got, err)
	}
}

func TestOnlyWhatIsMissingNeedsRoom(t *testing.T) {
	cacheIn(t, t.TempDir())
	before := sizes
	t.Cleanup(func() { sizes = before })
	word, _ := serve(t, []byte("word"))
	other, _ := serve(t, []byte("other"))
	stranger, _ := serve(t, []byte("nobody measured this"))
	index := result.Input{Kind: made, From: []string{"word"}, Run: "true"}
	raw, err := json.Marshal(map[string]int64{sized("word", word): 100, sized("other", other): 10, sized("index", index): 1})
	if err != nil {
		t.Fatal(err)
	}
	sizes = raw
	small := result.Ordered[result.Input]{{Key: "word", Value: word}, {Key: "index", Value: index}}
	large := result.Ordered[result.Input]{{Key: "word", Value: word}, {Key: "other", Value: other}}
	unknown := result.Ordered[result.Input]{{Key: "stranger", Value: stranger}}

	want := func(when string, copies int, together, largest int64, unmeasured ...string) {
		t.Helper()
		got, err := Needed(copies, small, large, unknown, unknown)
		if err != nil || got.Together != together || got.Largest != largest || !slices.Equal(got.Unmeasured, unmeasured) {
			t.Errorf("%s: got %+v, %v", when, got, err)
		}
	}
	want("nothing is there", 2, 222, 220, "stranger")
	want("a recording keeps one copy", 1, 111, 110, "stranger")
	if _, err := Fetch(t.Context(), "word", word); err != nil {
		t.Fatal(err)
	}
	want("one copy of a word is there", 2, 121, 120, "stranger")
	want("a recording has its word", 1, 10, 10, "stranger")
	if _, err := Twin(t.Context(), "word", word); err != nil {
		t.Fatal(err)
	}
	if _, err := Fetch(t.Context(), "stranger", stranger); err != nil {
		t.Fatal(err)
	}
	want("the word is there twice", 2, 20, 20, "stranger")
	if _, err := Twin(t.Context(), "stranger", stranger); err != nil {
		t.Fatal(err)
	}
	want("only the other one is missing", 2, 20, 20)
}
