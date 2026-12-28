package ceiling

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// ActsFile holds how often our wrapper would act in published sessions, seen from the root of the repository.
const ActsFile = "docs/wrapper-acts.json"

// Way is a shorter way that our wrapper knows, the command that it takes over, and the test that measured it.
// Waits says which question of its own test it did not pass; it is empty for a way that is proven on its command.
type Way struct {
	Name, Command, Test, Arm, Waits string

	function    string
	words       []string
	flags       []string
	least, most int
	ending      string
	short       *regexp.Regexp
}

const (
	leastJSON = 1500
	mostJSON  = 30_000
	mostFiles = 1000
)

var (
	nothing    = regexp.MustCompile(`^$`)
	errorsOnly = regexp.MustCompile(`^2>\S+$`)
	// Ways are those of our wrapper that shorten the output of a command.
	Ways = []Way{
		{Name: "wc", Command: "wc -l FILE", Test: "rtk-wc", Arm: "rtk", function: "wc", words: []string{"wc", "-l"}, least: 1, most: mostFiles, short: regexp.MustCompile(`^<`)},
		{Name: "git status", Command: "git status", Test: "rtk-git-status", Arm: "expert-flags", function: "git status", words: []string{"git", "status"}, short: unchanged["git status"]},
		{Name: "git show", Command: "git show", Test: "rtk-git-show", Arm: "expert-flags", function: "git show", words: []string{"git", "show"}, flags: []string{"--"}, most: mostFiles, short: regexp.MustCompile(`^(-U0|--unified=0|--name-only|--name-status|--oneline|--format.*|--pretty.*)$`)},
		{Name: "git log", Command: "git log", Test: "rtk-git-log", Arm: "expert-flags", function: "git log", words: []string{"git", "log"}, flags: []string{"--", "-n"}, most: mostFiles, short: unchanged["git log"]},
		{Name: "grep", Command: "grep -rn WORD FOLDER", Test: "rtk-grep", Arm: "expert-flags", Waits: "could be luck", function: "grep", words: []string{"grep", "-rn"}, least: 1, most: 2, short: regexp.MustCompile(`^--heading$`)},
		{Name: "find", Command: "find FOLDER -name NAME", Test: "rtk-find", Arm: "expert-flags", function: "find", words: []string{"find"}, flags: []string{"-name", "-iname", "-type", "-not", "-path", "-maxdepth", "-mindepth"}, least: 1, most: mostFiles, short: regexp.MustCompile(`^-printf$`)},
		{Name: "ls", Command: "ls -R FOLDER", Test: "rtk-ls", Arm: "expert-flags", Waits: "could be luck", function: "ls", words: []string{"ls", "-R"}, least: 1, most: 1, short: nothing},
		{Name: "json", Command: "cat FILE.json", Test: "toon-json", Arm: "jq-compact", function: "cat", words: []string{"cat"}, least: 1, most: 1, ending: ".json", short: nothing},
		{Name: "git diff", Command: "git diff", Test: "rtk-git-diff", Arm: "expert-flags", Waits: "could be luck", function: "git diff", words: []string{"git", "diff"}, flags: []string{"--"}, most: mostFiles, short: unchanged["git diff"]},
		{Name: "html", Command: "cat FILE.html", Test: "html-to-markdown", Arm: "strip-tags", Waits: "leaves something out", function: "cat", words: []string{"cat"}, least: 1, most: 1, ending: ".html", short: nothing},
	}
)

// Acting is what the sessions of one recording say about every way. Alone counts the lines that are one simple command.
type Acting struct {
	Case     string  `json:"case"`
	Side     string  `json:"side"`
	Sessions int     `json:"sessions"`
	Lines    int     `json:"shell_lines"`
	Alone    int     `json:"one_simple_command"`
	Ways     []Acted `json:"ways"`
}

// Acted sorts the calls of one command by their form. Chars are what they printed, before any shortening.
type Acted struct {
	Way           string `json:"way"`
	AloneSessions int    `json:"alone_sessions"`
	// Alone is what our wrapper takes over.
	Alone          int `json:"alone"`
	AloneChars     int `json:"alone_chars"`
	JoinedSessions int `json:"joined_sessions"`
	// Joined has the plain form too, beside other commands or in front of a pipe.
	Joined         int `json:"joined"`
	JoinedChars    int `json:"joined_chars"`
	ShortSessions  int `json:"short_sessions"`
	Short          int `json:"short"`
	DirectSessions int `json:"direct_sessions"`
	// Direct is what a small program in front of the real one could take over: exactly the form that was measured, on its
	// own or beside others, and what it prints goes to the agent and not into a pipe or a file.
	Direct int `json:"direct"`
	Other  int `json:"other"`
}

// NewActing is the empty count of a recording.
func NewActing(name, side string) Acting {
	out := Acting{Case: name, Side: side}
	for _, way := range Ways {
		out.Ways = append(out.Ways, Acted{Way: way.Name})
	}
	return out
}

// Add reads one saved stream, which must have the given SHA-256, and counts its calls.
func (a *Acting) Add(folder, name, want string) error {
	_, calls, err := stream(folder, name, want)
	if err != nil {
		return err
	}
	a.Sessions++
	before := slices.Clone(a.Ways)
	for _, is := range calls {
		if is.bash {
			a.line(is)
		}
	}
	for i, was := range before {
		now := &a.Ways[i]
		now.AloneSessions += min(1, now.Alone-was.Alone)
		now.JoinedSessions += min(1, now.Joined-was.Joined)
		now.ShortSessions += min(1, now.Short-was.Short)
		now.DirectSessions += min(1, now.Direct-was.Direct)
	}
	return nil
}

func (a *Acting) line(is *call) {
	words, all := simple(is.shell), steps(is.shell)
	a.Lines++
	if words != nil {
		a.Alone++
	}
	shares := sharesOf(all, is.output)
	straight := direct(is.shell)
	for i, way := range Ways {
		count, seen := &a.Ways[i], false
		for _, own := range straight {
			if way.ending == "" && way.takes(own, "") {
				count.Direct++
			}
		}
		if way.takes(words, is.output) && (way.ending != "" || reached(all[0].name, all[0].function, all[0].rest)) {
			count.Alone, count.AloneChars = count.Alone+1, count.AloneChars+len(is.output)
			continue
		}
		for _, one := range all {
			switch {
			case one.function != way.function || !way.named(one.rest):
			case slices.ContainsFunc(one.rest, way.short.MatchString):
				count.Short++
			case words == nil && (way.ending != "" || reached(one.name, one.function, one.rest)):
				count.Joined++
				if !seen {
					count.JoinedChars += int(shares[one.function] * float64(len(is.output)))
				}
				seen = true
			default:
				count.Other++
			}
		}
	}
}

func direct(shell string) [][]string {
	var out [][]string
	lines := parse(shell)
	for i, words := range lines.out {
		for len(words) > 0 && (assignment.MatchString(words[0]) || slices.Contains(leading, words[0])) {
			words = words[1:]
		}
		words = slices.DeleteFunc(slices.Clone(words), errorsOnly.MatchString)
		if !lines.onward[i] && len(words) > 0 && !slices.ContainsFunc(words, func(word string) bool { return strings.ContainsAny(word, ">`()") }) {
			out = append(out, words)
		}
	}
	return out
}

func (w Way) named(rest []string) bool {
	files := slices.DeleteFunc(slices.Clone(rest), func(word string) bool { return strings.HasPrefix(word, "-") || strings.Contains(word, ">") })
	return w.ending == "" || len(files) == 1 && strings.HasSuffix(files[0], w.ending)
}

func (w Way) takes(words []string, output string) bool {
	if len(words) < len(w.words) || !slices.Equal(words[:len(w.words)], w.words) {
		return false
	}
	others := 0
	for _, word := range words[len(w.words):] {
		if !strings.HasPrefix(word, "-") {
			others++
		} else if !slices.Contains(w.flags, word) {
			return false
		}
	}
	if others < w.least || others > w.most || !w.named(words[len(w.words):]) {
		return false
	}
	return w.ending != ".json" || len(output) >= leastJSON && len(output) <= mostJSON && json.Valid([]byte(output))
}

const plainMarks = "_-./:=@%+,~"

func simple(shell string) []string {
	words, word, open := []string{}, strings.Builder{}, false
	text := strings.Trim(shell, " \n")
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == ' ' && open:
			words = append(words, word.String())
			word.Reset()
			open = false
		case c == ' ':
		case c == '\'' || c == '"':
			inside, _, closed := strings.Cut(text[i+1:], string(c))
			if !closed || strings.ContainsAny(inside, "\n\x00") || c == '"' && strings.ContainsAny(inside, "$`\\!") {
				return nil
			}
			word.WriteString(inside)
			open, i = true, i+1+len(inside)
		case c == '~' && !open:
			return nil
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(plainMarks, c) >= 0:
			word.WriteByte(c)
			open = true
		default:
			return nil
		}
	}
	if open {
		words = append(words, word.String())
	}
	if len(words) == 0 || words[0] == "" || strings.Contains(words[0], "=") {
		return nil
	}
	return words
}
