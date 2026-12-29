package audit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/tokens"
)

const (
	hostCut       = 30_000
	preview       = 2_000
	hostCutMetric = "tokens_after_host_cut"
	previewMetric = "tokens_after_preview"
	savedTo       = "/home/user/.claude/projects/-home-user-project/0123456789abcdef/tool-results/output.txt"
	noSize        = "the size in bytes of a text that is published cut is not known"
	cutShort      = "the text is published cut at 30,000 characters"
	notAll        = "a text that this needs is published cut or withheld"
)

var cutNote = regexp.MustCompile(`\n\[ai-tool-bench: the published copy stops here; the full text has (\d+) characters\]\n$`)

// Counters holds the two vocabularies.
type Counters struct {
	O200K, CL100K *tokens.Encoding
}

// LoadCounters reads both vocabularies from the cache folder or downloads them.
func LoadCounters(ctx context.Context, cache string) (Counters, error) {
	o200k, err := tokens.Load(ctx, "o200k_base", cache)
	if err != nil {
		return Counters{}, err
	}
	cl100k, err := tokens.Load(ctx, "cl100k_base", cache)
	return Counters{o200k, cl100k}, err
}

type published struct {
	content       string
	cut, withheld bool
	bytes         *float64
}

func (a *auditor) publishedText(entry node) *published {
	if entry.has("withheld") {
		return a.withheldText(entry)
	}
	if a.closed {
		a.report.differ("%s: the case closes the texts of this item, and one is published", entry.path)
	}
	name := entry.at("file").text()
	path := filepath.Join(a.root, "results", "evidence", a.report.Case, name)
	if !filepath.IsLocal(name) {
		a.report.differ("%s: %q is not a file name", entry.path, name)
		return nil
	}
	a.named[name] = true
	content, err := os.ReadFile(path)
	if err != nil {
		a.report.differ("%s: %v", entry.path, err)
		return nil
	}
	if namesAPerson(string(content)) {
		a.report.differ("%s: the published text %s", entry.path, holdsAnAddress)
	}
	sum := sha256.Sum256(content)
	digest := hex.EncodeToString(sum[:])
	characters := utf8.RuneCount(content)
	note := cutNote.FindSubmatchIndex(content)
	if digest != entry.at("sha256").text() && note != nil && utf8.RuneCount(content[:note[0]]) == hostCut {
		stated := string(content[note[2]:note[3]])
		length := entry.at("characters").number()
		if length == nil || strconv.FormatFloat(*length, 'f', -1, 64) != stated {
			a.report.differ("%s: published %v, the note in the text says %s", entry.at("characters").path, entry.at("characters").value, stated)
			entry.seen[entry.at("characters").path] = true
		}
		a.report.skip(entry.at("characters"), cutShort)
		a.report.unchecked("SHA-256: " + cutShort)
		return &published{content: string(content[:note[0]]), cut: true}
	}
	a.report.text(entry.at("sha256"), digest)
	a.report.number(entry.at("characters"), float64(characters))
	return &published{content: string(content)}
}

func (a *auditor) measure(metric metricSpec, text published) (float64, string) {
	if text.withheld {
		return 0, textWithheld
	}
	content := text.content
	if metric.Name == hostCutMetric {
		return float64(a.counters.O200K.Count(leading(content, hostCut))), ""
	}
	if metric.Name == previewMetric && text.long() {
		shown, ok := text.previewed()
		if !ok {
			return 0, noSize
		}
		return float64(a.counters.O200K.Count(shown)), ""
	}
	if text.cut {
		return 0, cutShort
	}
	switch metric.Name {
	case "tokens", previewMetric:
		return float64(a.counters.O200K.Count(content)), ""
	case "tokens_cl100k":
		return float64(a.counters.CL100K.Count(content)), ""
	case "bytes":
		return float64(len(content)), ""
	case "lines":
		return float64(countLines(content)), ""
	}
	return 0, "the documents do not define the metric " + metric.Name
}

func leading(text string, characters int) string {
	for at := range text {
		if characters == 0 {
			return text[:at]
		}
		characters--
	}
	return text
}

func countLines(text string) int {
	lines := strings.Count(text, "\n")
	if text != "" && !strings.HasSuffix(text, "\n") {
		lines++
	}
	return lines
}

func (a *auditor) measureText(metric metricSpec, texts []published) (float64, string) {
	switch len(texts) {
	case 0:
		return 0, "the case publishes a table and no text"
	case 1:
		return a.measure(metric, texts[0])
	}
	return 0, "the documents do not say how several texts of one side add up"
}

func (a *auditor) unnamedTexts() error {
	files, err := os.ReadDir(filepath.Join(a.root, "results", "evidence", a.report.Case))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, file := range files {
		if !a.named[file.Name()] {
			a.report.differ("evidence/%s/%s: no result names this text", a.report.Case, file.Name())
		}
	}
	return nil
}

func readPage(path string) (string, error) {
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("page: %w", err)
	}
	return string(bytes.TrimSpace(content)), nil
}
