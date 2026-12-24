// Package measure turns a text into one number.
package measure

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// HostLimit is the number of characters after which agent hosts cut a long output themselves.
const HostLimit = 30_000

// The metrics that count what is left after an agent host shortened a long output.
const (
	AfterHostCut = "tokens_after_host_cut"
	AfterPreview = "tokens_after_preview"
)

const (
	previewLimit = 2_000
	previewNote  = "Output too large (%.1fKB). Full output saved to: " +
		"/home/user/.claude/projects/-home-user-project/0123456789abcdef/tool-results/output.txt\n\nPreview (first 2KB):\n%s\n...\n"
	mainEncoding   = "o200k_base"
	secondEncoding = "cl100k_base"
)

// Builtin measures a text with a metric that needs no command and reports whether the name is one of them.
func Builtin(name, text string) (float64, bool) {
	switch name {
	case "tokens":
		return float64(Tokens(text, mainEncoding)), true
	case "tokens_cl100k":
		return float64(Tokens(text, secondEncoding)), true
	case AfterHostCut, AfterPreview:
		seen, _ := HostView(name, text)
		return float64(Tokens(seen, mainEncoding)), true
	case "bytes":
		return float64(len(text)), true
	case "lines":
		return float64(lines(text)), true
	default:
		return 0, false
	}
}

// HostView is the part of a text that an agent sees in the model of one metric, and whether the metric has such a model.
// Above HostLimit one host keeps the first HostLimit characters and the other gives a preview and a file path.
func HostView(metric, text string) (string, bool) {
	switch metric {
	case AfterHostCut:
		return firstCharacters(text, HostLimit), true
	case AfterPreview:
		if utf8.RuneCountInString(text) <= HostLimit {
			return text, true
		}
		return fmt.Sprintf(previewNote, float64(len(text))/1024, firstCharacters(text, previewLimit)), true
	default:
		return text, false
	}
}

// HostText is HostView without the notice that a host adds, so that no invented word counts as information.
func HostText(metric, text string) (string, bool) {
	seen, cuts := HostView(metric, text)
	if metric == AfterPreview && utf8.RuneCountInString(text) > HostLimit {
		return firstCharacters(text, previewLimit), cuts
	}
	return seen, cuts
}

func firstCharacters(text string, most int) string {
	seen := 0
	for at := range text {
		if seen == most {
			return text[:at]
		}
		seen++
	}
	return text
}

func lines(text string) int {
	const breaks = "\n\r\v\f\x1c\x1d\x1e\u0085\u2028\u2029"
	count := 0
	for text != "" {
		count++
		at := strings.IndexAny(text, breaks)
		if at < 0 {
			break
		}
		_, size := utf8.DecodeRuneInString(text[at:])
		if strings.HasPrefix(text[at:], "\r\n") {
			size = len("\r\n")
		}
		text = text[at+size:]
	}
	return count
}
