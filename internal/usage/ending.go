package usage

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var looks = []string{"grep", "git diff", "sed -n", "ls", "find", "cat", "git status", "head", "git log", "wc", "tail", "git show", "awk", "git branch", "diff", "nl", "git blame"}

var leftOut = []string{"rg", "git tag"}

var ownReaders = []string{"cat", "sed -n", "head", "tail", "nl", "awk"}

var reasons = []struct {
	way     string
	pattern *regexp.Regexp
}{
	{"no such file", regexp.MustCompile(`No such file or directory|cannot access|does not exist|can't read`)},
	{"is a directory", regexp.MustCompile(`Is a directory`)},
	{"not a git repository", regexp.MustCompile(`(?i)not a git repository`)},
	{"unknown revision or path", regexp.MustCompile(`unknown revision|ambiguous argument|bad revision|bad object|not in the working tree|path .* does not exist|no such path|invalid object name|exists on disk, but not in`)},
	{"wrong option", regexp.MustCompile(`(?i)unrecognized option|invalid option|unknown option|usage:|unrecognized argument|Not a git repository. Use --no-index`)},
	{"bad pattern", regexp.MustCompile(`(?i)Unmatched|Invalid|unterminated|unexpected`)},
	{"permission denied", regexp.MustCompile(`Permission denied`)},
	{"command not found", regexp.MustCompile(`command not found`)},
	{"time limit or signal", regexp.MustCompile(`(?i)timed out|timeout|Killed|Terminated`)},
}

var (
	exitLine = regexp.MustCompile(`^Exit code (\p{Nd}+)`)
	exitOnly = regexp.MustCompile(`^(Exit code \p{Nd}+)?$`)
	message  = regexp.MustCompile(`(?m)^(?:Binary file .* matches|(?:grep|ls|find|cat|head|tail|wc|sed|diff|awk|nl|gawk|mawk): .*|(?:warning|error|fatal|hint): .*|total \p{Nd}+|==> .* <==)$`)
	withPath = regexp.MustCompile(`^([\p{L}\p{N}_]+): .*?: ([\p{L}\p{N}_ ]+)$`)
	digits   = regexp.MustCompile(`\p{Nd}+`)
	binary   = regexp.MustCompile(`Binary file .* matches`)
)

type event struct {
	Type    string          `json:"type"`
	ID      any             `json:"tool_call_id"`
	Input   any             `json:"input"`
	Content json.RawMessage `json:"content"`
	Error   json.RawMessage `json:"error"`
	Code    *float64        `json:"exit_code"`
	Status  any             `json:"status"`
}

type answer struct {
	text  string
	plain bool
	code  *int
}

func absent(raw json.RawMessage) bool { return len(raw) == 0 || string(raw) == "null" }

func (e event) read() (answer, bool) {
	a := answer{}
	if e.Code != nil {
		code := int(*e.Code)
		a.code = &code
	}
	switch {
	case !absent(e.Content) && json.Unmarshal(e.Content, &a.text) == nil:
		a.plain = true
	case absent(e.Content) && !absent(e.Error):
		output, ran := failedOutput(e.Error)
		if !ran {
			return a, false
		}
		a.text = output
	default:
		a.text = dumped(e.Content)
	}
	if m := exitLine.FindStringSubmatch(a.text); a.code == nil && m != nil {
		if code, err := strconv.Atoi(m[1]); err == nil {
			a.code = &code
		}
	}
	return a, true
}

func failedOutput(raw json.RawMessage) (string, bool) {
	var text string
	fields := map[string]string{}
	if json.Unmarshal(raw, &text) == nil {
		fields, _ = dictionary(text)
	} else {
		var object map[string]any
		if json.Unmarshal(raw, &object) != nil {
			return "", false
		}
		for name, value := range object {
			fields[name], _ = value.(string)
		}
	}
	return fields["output"], fields["type"] == "shell_non_zero_exit_code"
}

func reason(kind string, code *int, text string) string {
	head := first(text, 4000)
	for _, r := range reasons {
		if r.pattern.MatchString(head) {
			return r.way
		}
	}
	switch {
	case exitOnly.MatchString(strings.TrimFunc(text, space)):
		return "prints nothing"
	case code != nil && *code == 1 && (kind == "diff" || kind == "grep"):
		return "prints a result"
	}
	return "other"
}

func first(text string, runes int) string {
	n := 0
	for at := range text {
		if n == runes {
			return text[:at]
		}
		n++
	}
	return text
}

func alone(pipelines [][]string) (string, bool) {
	if len(pipelines) == 2 {
		if name, _ := Name(pipelines[0][0]); name == "cd" {
			pipelines = pipelines[1:]
		}
	}
	if len(pipelines) != 1 || len(pipelines[0]) != 1 {
		return "", false
	}
	name, _ := Name(pipelines[0][0])
	return name, slices.Contains(looks, name)
}

func failure(kind string, a answer, status any) (string, bool) {
	if (a.code == nil || *a.code == 0) && status != "error" && status != "failed" {
		return "", false
	}
	code := "unknown"
	if a.code != nil {
		code = strconv.Itoa(*a.code)
	}
	return kind + ": exit " + code + ": " + reason(kind, a.code, a.text), true
}

func quiet(kind string, a answer, status any) []string {
	if !a.plain || status == "error" || (a.code != nil && *a.code != 0) {
		return nil
	}
	if strings.TrimFunc(a.text, space) == "" {
		return []string{kind + ": exit 0: prints nothing"}
	}
	out := []string{}
	program, _, _ := strings.Cut(kind, " ")
	for _, line := range message.FindAllString(a.text, -1) {
		if strings.Contains(line, ": ") {
			line = first(withPath.ReplaceAllString(line, "$1: PATH: $2"), 60)
		} else {
			line = first(binary.ReplaceAllString(digits.ReplaceAllString(line, "N"), "Binary file PATH matches"), 40)
		}
		if !slices.Contains(ownReaders, kind) || strings.HasPrefix(line, program) {
			out = append(out, kind+": exit 0: "+line)
		}
	}
	return out
}
