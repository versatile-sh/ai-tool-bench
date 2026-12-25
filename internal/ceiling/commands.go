// Package ceiling counts how much of the price of real sessions the output of each command makes.
package ceiling

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

// Part is one command of a line of shell. Reached says that the shorter way of its function would change this form of it.
type Part struct {
	Function string
	Reached  bool
}

var (
	heredoc    = regexp.MustCompile(`^<<-?\s*['"]?(\w+)['"]?`)
	assignment = regexp.MustCompile(`^\w+=`)
	recursive  = regexp.MustCompile(`^(-[a-zA-Z]*[rR][a-zA-Z]*|--recursive|--include.*)$`)
	nameless   = regexp.MustCompile(`^(-[a-zA-Z]*[lLcqh][a-zA-Z]*|--count|--quiet|--no-filename|--files-with.*|--heading)$`)
	manyFiles  = regexp.MustCompile(`\.\w+$|\*`)
	folders    = regexp.MustCompile(`^-[a-zA-Z]*R[a-zA-Z]*$`)
	leading    = []string{"do", "then", "else", "if", "while", "until", "(", "{", "time", "command", "env", "!"}
	silent     = []string{"cd", "echo", "printf", "true", "export", "set", "for", "done", "fi", "}", ")", ".", ""}
	joined     = map[string]string{"egrep": "grep", "fgrep": "grep", "rg": "grep", "git grep": "grep", "head": "sed", "tail": "sed"}
	unchanged  = map[string]*regexp.Regexp{
		"git status": regexp.MustCompile(`^(-s|-sb|-bs|--short|--porcelain.*)$`),
		"git diff":   regexp.MustCompile(`^(-U0|--unified=0|--numstat|--shortstat|--name-only|--name-status|--quiet|--check)$`),
		"git show":   regexp.MustCompile(`^(-U0|--unified=0|--name-only|--name-status|--oneline|--format.*|--pretty.*|[^-:][^:]*:.+)$`),
		"git log":    regexp.MustCompile(`^(--oneline|--format.*|--pretty.*)$`),
		"find":       regexp.MustCompile(`^(-printf|-exec|-execdir|-delete|-print0)$`),
		"jq":         regexp.MustCompile(`^(-[a-z]*c[a-z]*|--compact-output)$`),
	}
	forms = map[string]*regexp.Regexp{
		"git status": regexp.MustCompile(`(?m)^(On branch |HEAD detached|Not currently on|Changes |Untracked files|nothing to commit)`),
		"git diff":   regexp.MustCompile(`(?m)^(diff --git | \S.* \| +(\d+|Bin))`),
		"git show":   regexp.MustCompile(`(?m)^commit [0-9a-f]{7,64}`),
		"git log":    regexp.MustCompile(`(?m)^commit [0-9a-f]{7,64}`),
	}
	lines = map[string]*regexp.Regexp{
		"grep": regexp.MustCompile(`^([^\s:]+[:-]\d+[:-]|[\w./@-]+\.\w+:)`),
		"wc":   regexp.MustCompile(`^\s*\d+( \S+)?\s*$`),
	}
)

func known(function string) bool { return forms[function] != nil || lines[function] != nil }

// Parts names the commands of a line of shell whose output can reach the reader; what stands behind a pipe is not one of them.
func Parts(shell string) []Part {
	out := []Part{}
	for _, one := range steps(shell) {
		out = append(out, Part{one.function, reached(one.name, one.function, one.rest)})
	}
	return out
}

type step struct {
	name, function string
	rest           []string
}

func steps(shell string) []step {
	out := []step{}
	for _, words := range split(shell) {
		for len(words) > 0 && (assignment.MatchString(words[0]) || slices.Contains(leading, words[0])) {
			words = words[1:]
		}
		if len(words) == 0 {
			continue
		}
		name, rest := path.Base(strings.Trim(words[0], "(){}")), words[1:]
		if slices.Contains(silent, name) || strings.HasPrefix(name, "#") {
			continue
		}
		if name == "git" {
			for len(rest) > 0 && strings.HasPrefix(rest[0], "-") {
				skip := 1
				if rest[0] == "-C" || rest[0] == "-c" {
					skip = 2
				}
				rest = rest[min(skip, len(rest)):]
			}
			if len(rest) == 0 {
				continue
			}
			name, rest = "git "+rest[0], rest[1:]
		}
		function := name
		if as, ok := joined[name]; ok {
			function = as
		}
		out = append(out, step{name, function, rest})
	}
	return out
}

func reached(name, function string, rest []string) bool {
	has := func(form *regexp.Regexp) bool { return slices.ContainsFunc(rest, form.MatchString) }
	switch function {
	case "grep":
		files := 0
		for _, word := range rest {
			if !strings.HasPrefix(word, "-") && manyFiles.MatchString(word) {
				files++
			}
		}
		return !has(nameless) && (name == "git grep" || name == "rg" || has(recursive) || files > 1)
	case "ls":
		return has(folders)
	case "wc":
		return slices.Contains(rest, "-l") && !strings.HasPrefix(rest[len(rest)-1], "-")
	}
	form, ok := unchanged[function]
	return ok && !has(form)
}

// Own is the share of an output that a function can have written; one command alone wrote all of it.
func Own(function, output string, alone bool) float64 {
	switch {
	case output == "":
		return 0
	case alone || !known(function):
		return 1
	case forms[function] != nil:
		at := forms[function].FindStringIndex(output)
		if at == nil {
			return 0
		}
		return float64(len(output)-at[0]) / float64(len(output))
	}
	own := 0
	for line := range strings.Lines(output) {
		if lines[function].MatchString(line) {
			own += len(line)
		}
	}
	return float64(own) / float64(len(output))
}

type reader struct {
	out     [][]string
	onward  []bool
	words   []string
	word    strings.Builder
	open    bool
	piped   bool
	waiting string
}

func (r *reader) put(c byte) {
	r.word.WriteByte(c)
	r.open = true
}

func (r *reader) flush() {
	if r.open {
		r.words = append(r.words, r.word.String())
	}
	r.word.Reset()
	r.open = false
}

func (r *reader) end(pipe bool) {
	r.flush()
	if len(r.words) > 0 && !r.piped {
		r.out, r.onward = append(r.out, r.words), append(r.onward, pipe)
	}
	r.words, r.piped = nil, pipe
}

func (r *reader) skip(text string) int {
	n := 0
	for line := range strings.Lines(text) {
		n += len(line)
		if strings.TrimSpace(line) == r.waiting {
			break
		}
	}
	r.waiting = ""
	return n
}

func split(shell string) [][]string { return parse(shell).out }

func parse(shell string) *reader {
	r, quote := &reader{}, byte(0)
	for i := 0; i < len(shell); i++ {
		c, rest := shell[i], shell[i+1:]
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case quote != '\'' && c == '\\' && rest != "":
			i++
			if rest[0] != '\n' {
				r.put(rest[0])
			}
		case quote != 0:
			r.put(c)
		case c == '\'' || c == '"':
			quote, r.open = c, true
		case strings.HasPrefix(shell[i:], "<<<"):
			i += 2
		case r.waiting == "" && heredoc.MatchString(shell[i:]):
			found := heredoc.FindStringSubmatch(shell[i:])
			r.waiting = found[1]
			i += len(found[0]) - 1
		case c == '\n' && r.waiting != "":
			i += r.skip(rest)
			r.end(false)
		case c == ' ' || c == '\t':
			r.flush()
		case c == '&' && (strings.HasSuffix(shell[:i], ">") || strings.HasPrefix(rest, ">")):
			r.put(c)
		case c == '|' && !strings.HasPrefix(rest, "|"):
			r.end(true)
		case strings.IndexByte(";\n&|", c) >= 0:
			for i+1 < len(shell) && shell[i+1] == c {
				i++
			}
			r.end(false)
		default:
			r.put(c)
		}
	}
	r.end(false)
	return r
}
