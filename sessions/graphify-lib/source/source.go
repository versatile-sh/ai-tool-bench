// Package source reads the functions of a code base with a plain text search, without a language server.
package source

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const longestLine = 400

var (
	files   = regexp.MustCompile(`\.(go|tsx?|jsx?|vue|rs|py)$`)
	defines = regexp.MustCompile(`^\s*(?:export |default |pub(?:\([^)]*\))? |async |unsafe |const |static |private |public |protected )*(?:func(?: \([^)]*\))?|fn|def|function\*?) (\w+)|^\s+(?:async |static |private |public |protected |get |set )*\*?(\w+)\s*(?:<[^()]*>)?\([^;]*\)\s*(?::[^;=]*)?\{\s*$`)
	holders = regexp.MustCompile(`^\s*(?:export |default |abstract |pub(?:\([^)]*\))? )*(?:class |impl(?:<[^{]*?>)? (?:[^{]* for )?)(\w+)|^func \(\w+ \*?(\w+)`)
	same    = regexp.MustCompile(`^\s*(?:[)\]{]|where\b|->|//|/\*|\*|#|\w+:\s*$)`)
	control = []string{"if", "for", "while", "switch", "catch", "match", "return", "function", "func", "new", "await"}
)

// Text holds the lines of each file with code, by the path of the file from the root.
type Text map[string][]string

// Load reads every file with code below a folder.
func Load(dir string) (Text, error) {
	out := Text{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		name, err := filepath.Rel(dir, path)
		if err != nil || !entry.Type().IsRegular() || !files.MatchString(name) {
			return err
		}
		raw, err := os.ReadFile(path)
		out[name] = strings.Split(string(raw), "\n")
		return err
	})
	return out, err
}

// Long reports whether a line is too long to be written by a person.
func Long(line string) bool { return len(line) > longestLine }

// Defined names the function that a line begins to define, or is empty.
func Defined(line string) string {
	if Long(line) || !strings.Contains(line, "(") {
		return ""
	}
	found := defines.FindStringSubmatch(line)
	if found == nil || slices.Contains(control, found[2]) {
		return ""
	}
	return found[1] + found[2]
}

func indent(line string) int { return len(line) - len(strings.TrimLeft(line, " \t")) }

func holder(line string) string {
	if found := holders.FindStringSubmatch(line); found != nil {
		return found[1] + found[2]
	}
	return ""
}

// Owner names the type around a line of a file, or is empty; lines count from 1.
func (t Text) Owner(file string, at int) string {
	lines := t[file]
	inside := 1 << 20
	for i := at - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "" || i < at-1 && indent(lines[i]) >= inside {
			continue
		}
		inside = indent(lines[i])
		if name := holder(lines[i]); name != "" {
			return name
		}
		if inside == 0 && i < at-1 && Defined(lines[i]) != "" {
			return ""
		}
	}
	return ""
}

type scope struct {
	depth int
	name  string
}

// Around names the function around each line of a file, with its type if it has one; a line that defines a function belongs to it.
func (t Text) Around(file string) []string {
	var open []scope
	out := make([]string, len(t[file]))
	for i, line := range t[file] {
		if strings.TrimSpace(line) != "" && !same.MatchString(line) {
			depth, name := indent(line), Defined(line)
			for len(open) > 0 && open[len(open)-1].depth >= depth {
				open = open[:len(open)-1]
			}
			if name != "" {
				if owner := t.Owner(file, i+1); owner != "" {
					name = owner + "." + name
				}
				open = append(open, scope{depth, name})
			}
		}
		if len(open) > 0 {
			out[i] = open[len(open)-1].name
		}
	}
	return out
}

// Bare is the name of a function without its type.
func Bare(name string) string { return name[strings.LastIndexByte(name, '.')+1:] }
