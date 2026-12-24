package measure

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/pkoukk/tiktoken-go-loader/assets"
)

type counted struct {
	Kind   string `json:"kind"`
	Text   string `json:"text"`
	Main   int    `json:"o200k_base"`
	Second int    `json:"cl100k_base"`
}

func officialCounts(t *testing.T) []counted {
	t.Helper()
	file, err := os.Open("testdata/tokens.jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	plain, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	var all []counted
	rows := bufio.NewScanner(plain)
	rows.Buffer(nil, 1<<24)
	for rows.Scan() {
		var row counted
		if err := json.Unmarshal(rows.Bytes(), &row); err != nil {
			t.Fatalf("line %d: %v", len(all)+1, err)
		}
		all = append(all, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return all
}

func TestTokensMatchOpenAI(t *testing.T) {
	t.Parallel()
	all := officialCounts(t)
	kinds := map[string]int{}
	for _, row := range all {
		kinds[row.Kind]++
	}
	for _, kind := range []string{"published", "special", "character", "emoji", "spaces", "digits", "control", "long s", "trailing"} {
		if kinds[kind] == 0 {
			t.Errorf("the reference file has no text of the kind %q", kind)
		}
	}
	if len(all) < 5000 {
		t.Fatalf("the reference file has only %d texts", len(all))
	}
	const parts = 3
	for part := range parts {
		t.Run(fmt.Sprintf("part %d", part), func(t *testing.T) {
			t.Parallel()
			for i := part; i < len(all); i += parts {
				row := all[i]
				if got := Tokens(row.Text, "o200k_base"); got != row.Main {
					t.Errorf("%s o200k_base %.80q: got %d want %d", row.Kind, row.Text, got, row.Main)
				}
				if got := Tokens(row.Text, "cl100k_base"); got != row.Second {
					t.Errorf("%s cl100k_base %.80q: got %d want %d", row.Kind, row.Text, got, row.Second)
				}
			}
		})
	}
}

func TestVocabulariesAreTheOfficialFiles(t *testing.T) {
	for name, want := range map[string]string{
		"o200k_base":  "446a9538cb6c348e3516120d7c08b09f57c36495e2acfffe59a5bf8b0cfb1a2d",
		"cl100k_base": "223921b76ee99bde995b7ff738513eef100fb51d18c93597a113bcffe865b2a7",
	} {
		raw, err := assets.Assets.ReadFile(name + ".tiktoken")
		if err != nil {
			t.Fatal(err)
		}
		if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != want {
			t.Errorf("%s is not the file that tiktoken pins", name)
		}
	}
}

func TestLinesAndBytesMatchTheReference(t *testing.T) {
	raw, err := os.ReadFile("testdata/lines.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Text         string
		Lines, Bytes float64
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("the reference file is empty")
	}
	for _, row := range rows {
		if got, _ := Builtin("lines", row.Text); got != row.Lines {
			t.Errorf("lines of %q: got %v want %v", row.Text, got, row.Lines)
		}
		if got, _ := Builtin("bytes", row.Text); got != row.Bytes {
			t.Errorf("bytes of %q: got %v want %v", row.Text, got, row.Bytes)
		}
	}
}

func TestBuiltinPicksTheRightCount(t *testing.T) {
	const text = "naïve 日本語 русский"
	main, second := float64(Tokens(text, "o200k_base")), float64(Tokens(text, "cl100k_base"))
	if main == second {
		t.Fatal("the sample cannot tell the two encodings apart")
	}
	for name, want := range map[string]float64{"tokens": main, "tokens_after_host_cut": main, "tokens_cl100k": second} {
		got, ok := Builtin(name, text)
		if !ok || got != want {
			t.Errorf("%s: got %v, %v want %v", name, got, ok, want)
		}
	}
	if got, ok := Builtin("words", text); ok || got != 0 {
		t.Errorf("an unknown metric gave %v, %v", got, ok)
	}
}

func TestTheHostCutCountsCharactersNotBytes(t *testing.T) {
	kept := strings.Repeat("é b\n", HostLimit/4)
	want := float64(Tokens(kept, "o200k_base"))
	for name, text := range map[string]string{"at the limit": kept, "over the limit": kept + "cut away"} {
		if got, _ := Builtin("tokens_after_host_cut", text); got != want {
			t.Errorf("%s: got %v tokens, want %v", name, got, want)
		}
	}
	if whole, _ := Builtin("tokens", kept+"cut away"); whole <= want {
		t.Errorf("the plain count was cut too: %v", whole)
	}
}

func TestAnUnknownEncodingStops(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("an unknown encoding gave a number")
		}
	}()
	Tokens("a", "o200k")
}

func TestTokensFromManyGoroutines(t *testing.T) {
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			if got := Tokens("hello world", "o200k_base"); got != 2 {
				t.Errorf("got %d want 2", got)
			}
		})
	}
	group.Wait()
}
