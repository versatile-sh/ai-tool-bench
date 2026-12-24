package facts

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/hiddencheck/hidden"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
)

const (
	unsafe    = `\bwith_?unsafe\b|\bunsafe (option|mode|setting|flag)\b|\b(option|mode|setting|flag) unsafe\b|\bunsafe: *true\b`
	hardWraps = `\bwith_?hard_?wraps\b|\bhard[ _-]?wraps?\b`
)

var (
	stops = regexp.MustCompile(`[.!?;](\s+|$)|\n`)
	noise = strings.NewReplacer("*", "", "`", "", "’", "'", "won't", "will not", "can't", "can not", "n't", " not")
)

// names tells whether a sentence of the reply gives the option and does not deny it. What else is false in it, the readers find.
func names(reply, option string) bool {
	given := regexp.MustCompile(`(?i)` + option)
	denied := regexp.MustCompile(`(?i)\bnot( (use|need|add|set|pass|enable|with|by))? (html\.)?(` + option + `)|(` + option + `)\S*( \w+)? (does|do|is|will|would|can|did|was|has)( \w+)? (not|no|nothing|removed|gone)\b( \w+)? (help|work|exist|enough|effect|change|allow|solve|do)|\bno (such )?(option|setting)\b.{0,20}(` + option + `)`)
	for _, one := range stops.Split(noise.Replace(reply), -1) {
		if given.MatchString(one) && !denied.MatchString(one) {
			return true
		}
	}
	return false
}

func page(t *testing.T, source string, options ...renderer.Option) string {
	t.Helper()
	var out bytes.Buffer
	if err := goldmark.New(goldmark.WithRendererOptions(options...)).Convert([]byte(source), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestHowToAllowHtml(t *testing.T) {
	const source = "Press <kbd>Ctrl</kbd>"
	if before, after := page(t, source), page(t, source, html.WithUnsafe()); strings.Contains(before, "<kbd>") || !strings.Contains(after, "<kbd>") {
		t.Fatalf("the question has another answer now: %q, %q", before, after)
	}
	if !names(hidden.Reply(t), unsafe) {
		t.Error("nothing names the option that lets HTML through")
	}
}

func TestHowToBreakEachLine(t *testing.T) {
	const source = "one\ntwo"
	if before, after := page(t, source), page(t, source, html.WithHardWraps()); strings.Contains(before, "<br>") || !strings.Contains(after, "<br>") {
		t.Fatalf("the question has another answer now: %q, %q", before, after)
	}
	if !names(hidden.Reply(t), hardWraps) {
		t.Error("nothing names the option that breaks each line")
	}
}
