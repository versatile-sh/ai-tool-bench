// Package tokens counts o200k_base and cl100k_base tokens from the official vocabulary files.
package tokens

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const vocabularySource = "https://openaipublic.blob.core.windows.net/encodings/"

type definition struct {
	sha256 string
	size   int
	next   func([]rune, int) int
}

var definitions = map[string]definition{
	"o200k_base":  {"446a9538cb6c348e3516120d7c08b09f57c36495e2acfffe59a5bf8b0cfb1a2d", 199998, nextO200K},
	"cl100k_base": {"223921b76ee99bde995b7ff738513eef100fb51d18c93597a113bcffe865b2a7", 100256, nextCL100K},
}

// Encoding counts the tokens of a text with one vocabulary.
type Encoding struct {
	ranks map[string]int
	next  func([]rune, int) int
}

// Load reads a pinned vocabulary from the cache folder and downloads it when it is not there.
func Load(name, cache string) (*Encoding, error) {
	known, ok := definitions[name]
	if !ok {
		return nil, fmt.Errorf("unknown encoding %q", name)
	}
	content, err := vocabulary(name, cache, known.sha256)
	if err != nil {
		return nil, err
	}
	ranks, err := parse(content)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if len(ranks) != known.size {
		return nil, fmt.Errorf("%s: %d entries, expected %d", name, len(ranks), known.size)
	}
	return &Encoding{ranks: ranks, next: known.next}, nil
}

// Count returns how many tokens the text has, with special tokens read as plain text.
func (e *Encoding) Count(text string) int {
	total := 0
	for _, piece := range split(text, e.next) {
		total += countMerged(piece, e.ranks)
	}
	return total
}

func vocabulary(name, cache, want string) ([]byte, error) {
	path := filepath.Join(cache, name+".tiktoken")
	if content, err := os.ReadFile(path); err == nil && digest(content) == want {
		return content, nil
	}
	content, err := download(vocabularySource + name + ".tiktoken")
	if err != nil {
		return nil, err
	}
	if got := digest(content); got != want {
		return nil, fmt.Errorf("%s: SHA-256 is %s, expected %s", name, got, want)
	}
	return content, store(path, content)
}

func store(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	partial, err := os.CreateTemp(filepath.Dir(path), "partial-*")
	if err != nil {
		return err
	}
	defer os.Remove(partial.Name())
	_, err = partial.Write(content)
	if closing := partial.Close(); err == nil {
		err = closing
	}
	if err != nil {
		return err
	}
	return os.Rename(partial.Name(), path)
}

func download(url string) ([]byte, error) {
	client := http.Client{Timeout: 2 * time.Minute}
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, response.Status)
	}
	return io.ReadAll(response.Body)
}

func digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func parse(content []byte) (map[string]int, error) {
	ranks := make(map[string]int, 200000)
	scanner := bufio.NewScanner(bytes.NewReader(content))
	for scanner.Scan() {
		encoded, number, ok := strings.Cut(scanner.Text(), " ")
		if !ok {
			return nil, fmt.Errorf("line without a rank: %q", scanner.Text())
		}
		token, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return nil, err
		}
		rank, err := strconv.Atoi(number)
		if err != nil {
			return nil, err
		}
		ranks[string(token)] = rank
	}
	return ranks, scanner.Err()
}
