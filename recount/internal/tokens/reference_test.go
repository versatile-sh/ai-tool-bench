package tokens

import (
	"context"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pkoukk/tiktoken-go"
)

const cache = "../../.cache"

type cachedVocabulary struct{}

func (cachedVocabulary) LoadTiktokenBpe(url string) (map[string]int, error) {
	name := strings.TrimSuffix(filepath.Base(url), ".tiktoken")
	content, err := vocabulary(context.Background(), name, cache, definitions[name].sha256)
	if err != nil {
		return nil, err
	}
	return parse(content)
}

func TestCountAgreesWithAnotherLibrary(t *testing.T) {
	texts := randomTexts(3000)
	files, err := filepath.Glob("../../../results/evidence/*/*.txt")
	if err != nil || len(files) == 0 {
		t.Fatalf("no published text found: %v", err)
	}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if len(content) < 100_000 {
			texts[file] = string(content)
		}
	}
	tiktoken.SetBpeLoader(cachedVocabulary{})
	for name := range definitions {
		ours, err := Load(t.Context(), name, cache)
		if err != nil {
			t.Fatal(err)
		}
		theirs, err := tiktoken.GetEncoding(name)
		if err != nil {
			t.Fatal(err)
		}
		for label, text := range texts {
			if got, want := ours.Count(text), len(theirs.EncodeOrdinary(text)); got != want {
				t.Errorf("%s, %s: got %d tokens, want %d", name, label, got, want)
			}
		}
	}
}

func randomTexts(count int) map[string]string {
	alphabet := []string{"a", "B", "ab", "The", "é", "字", "ǅ", "ʰ", "\u0301", "1", "23", "½", " ", "  ", "\t", "\n",
		"\r\n", "'s", "'LL", "'", "/", "//", "==", "🙂", "\u00a0", "_", "-"}
	random := rand.New(rand.NewPCG(1, 2))
	texts := map[string]string{}
	for range count {
		var text strings.Builder
		for range 1 + random.IntN(14) {
			text.WriteString(alphabet[random.IntN(len(alphabet))])
		}
		text.WriteString("a")
		texts["random "+text.String()] = text.String()
	}
	return texts
}

func TestLoadRefusesAnUnknownEncoding(t *testing.T) {
	if _, err := Load(t.Context(), "p50k_base", t.TempDir()); err == nil {
		t.Error("an unknown encoding was accepted")
	}
}
