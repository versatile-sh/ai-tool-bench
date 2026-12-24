// Package questions picks questions about public repositories by a fixed rule and asks a language server for the right answers.
package questions

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Plan names the repositories that are asked about and the language servers that know the answers.
type Plan struct {
	Languages    map[string]Language `toml:"languages"`
	Repositories []Repository        `toml:"repositories"`
}

// Language says which files hold the code of a language and how its server is installed and started.
type Language struct {
	Image string `toml:"image"`
	// Install runs once per repository with a network, Start without one. The repository is at /work, the shared tools are at /tools.
	Install string `toml:"install"`
	Start   string `toml:"start"`
	// Ready is a pattern in a message by which the server says that it knows all files; without it, the first request waits by itself.
	Ready string `toml:"ready"`
	ID    string `toml:"id"`
	Files string `toml:"files"`
	Skip  string `toml:"skip"`
	Tests string `toml:"tests"`
	// Joined stands between a type and its method in a question.
	Joined string `toml:"joined"`
	// Open is true for a server that knows only the files that its client opened.
	Open     bool           `toml:"open"`
	Settings map[string]any `toml:"settings"`
}

// Repository is an input of the case that is asked about; Install adds a step to the one of its language.
type Repository struct {
	Name     string `toml:"name"`
	Language string `toml:"language"`
	Install  string `toml:"install"`
	source   result.Input
}

// Read reads questions.toml of a case and the pinned repositories of its case.toml, which needs no items yet.
func Read(folder string) (Plan, error) {
	var p Plan
	var c struct {
		Inputs map[string]struct {
			Kind   string `toml:"kind"`
			URL    string `toml:"url"`
			Commit string `toml:"commit"`
			Depth  int    `toml:"depth"`
		} `toml:"inputs"`
	}
	file := filepath.Join(folder, "questions.toml")
	meta, err := toml.DecodeFile(file, &p)
	if err != nil {
		return Plan{}, err
	}
	for _, key := range meta.Undecoded() {
		if !slices.Contains(key, "settings") {
			return Plan{}, fmt.Errorf("%s: unknown key %q", file, key.String())
		}
	}
	if _, err := toml.DecodeFile(filepath.Join(folder, "case.toml"), &c); err != nil {
		return Plan{}, err
	}
	for i, r := range p.Repositories {
		_, known := p.Languages[r.Language]
		in, pinned := c.Inputs[r.Name]
		if !known || !pinned || in.Kind != "git" {
			return Plan{}, fmt.Errorf("%s: %q needs a known language and a git input of its name", file, r.Name)
		}
		p.Repositories[i].source = result.Input{Kind: in.Kind, URL: in.URL, Commit: in.Commit, Depth: in.Depth}
	}
	if len(p.Repositories) == 0 {
		return Plan{}, errors.New(file + ": no repositories")
	}
	return p, nil
}

type sorter struct{ files, skip, tests *regexp.Regexp }

func (l Language) sorter() (sorter, error) {
	var s sorter
	for _, e := range []struct {
		into *(*regexp.Regexp)
		text string
	}{{&s.files, l.Files}, {&s.skip, l.Skip}, {&s.tests, l.Tests}} {
		pattern, err := regexp.Compile(e.text)
		if err != nil || e.text == "" {
			return sorter{}, fmt.Errorf("files, skip and tests of a language must be patterns: %w", err)
		}
		*e.into = pattern
	}
	return s, nil
}

func lot(parts ...string) string {
	sum := sha256.New()
	for _, part := range parts {
		sum.Write([]byte(part + "\n"))
	}
	return hex.EncodeToString(sum.Sum(nil))
}
