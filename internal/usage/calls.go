package usage

import (
	"regexp"
	"slices"
	"strings"
)

var (
	asksAnywhere = []string{"--help", "-help", "-h", "--version", "-version", "-V"}
	asksFirst    = []string{"help", "version"}
	gitTakesNext = []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace"}
	neverADiff   = []string{"--no-ext-diff", "--no-patch", "-s", "--quiet", "--check", "--name-only", "--name-status", "--help", "-h"}
	otherForms   = []string{"--stat", "--shortstat", "--numstat", "--dirstat", "--summary", "--compact-summary", "--raw"}
	wholeDiff    = []string{"-p", "-u", "--patch", "--unified"}
	askWhere     = regexp.MustCompile(`\bcommand\s+-[vV]\b`)
	blockHeads   = regexp.MustCompile(`(?:\bfunction\s+)?[\w-]+\s*\(\)\s*\{|(?:\bcase\s+\S+\s+in|;;)\s+\(?[^\s()]+\)`)
)

// Calls counts how often a shell line names a program to run it, and how many of these calls ask for more than its help or
// version. A call in a loop or in a function counts once. With externalDiff, a git command that starts diff.external counts too.
func Calls(line, program string, externalDiff bool) (all, used int) {
	for _, words := range Programs(blockHeads.ReplaceAllString(askWhere.ReplaceAllString(line, "which"), "; ")) {
		if words = found(words); len(words) == 0 {
			continue
		}
		switch args := words[1:]; {
		case words[0] == "git" && externalDiff && startsExternalDiff(args):
			all, used = all+1, used+1
		case words[0] == program:
			if all++; !asks(args) {
				used++
			}
		}
	}
	return all, used
}

func found(words []string) []string {
	if at := slices.IndexFunc(words, func(word string) bool { return word == "-exec" || word == "-execdir" }); words[0] == "find" && at > 0 {
		return program(strings.Join(words[at+1:], " "))
	}
	return words
}

func asks(args []string) bool {
	return len(args) > 0 && slices.Contains(asksFirst, args[0]) || hasAny(args, asksAnywhere)
}

func hasAny(args, wanted []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		name, _, _ := strings.Cut(arg, "=")
		return slices.Contains(wanted, name)
	})
}

func startsExternalDiff(args []string) bool {
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		if slices.Contains(gitTakesNext, args[0]) && len(args) > 1 {
			args = args[1:]
		}
		args = args[1:]
	}
	if len(args) == 0 {
		return false
	}
	command, args := args[0], args[1:]
	if at := slices.Index(args, "--"); at >= 0 {
		args = args[:at]
	}
	whole := hasAny(args, wholeDiff) || slices.ContainsFunc(args, func(arg string) bool { return strings.HasPrefix(arg, "-U") })
	switch other := hasAny(args, otherForms); {
	case hasAny(args, neverADiff):
		return false
	case command == "diff":
		return whole || !other
	case command == "show":
		return slices.Contains(args, "--ext-diff") && (whole || !other)
	}
	return command == "log" && slices.Contains(args, "--ext-diff") && whole
}
