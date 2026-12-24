// Package judge is what every judge of a skill test shares. A judge is a program without a model that looks at a finished workspace.
package judge

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Place is what a judge can see.
type Place struct {
	// Repo is the workspace as the agent left it; the commit Base, or else the last one, is the state in which the agent found it.
	Repo string
	// Check is the hidden folder of the task.
	Check string
	// Lib holds the programs that run hidden tests.
	Lib string
	// Base is the commit in which the agent found the workspace. Empty means the last one.
	Base string
}

// Count is one number of a judge: so many right ones of so many.
type Count struct {
	Name  string
	Right int
	Of    int
}

// Check is one yes or no, under a name that the task lists in its checks.
type Check struct {
	Name   string
	Passed bool
}

// Result is what a judge says about a workspace. The first count decides, and the second one is the other half of the quality.
type Result struct {
	Counts []Count
	Checks []Check
}

// Fault is one thing that was planted. Its name is also the name of the hidden test that fails because of it.
type Fault struct {
	Name string `toml:"name"`
	Kind string `toml:"kind"`
	File string `toml:"file"`
	// Lines are lines of the file, without the space around them, that a right report can point to.
	Lines []string `toml:"lines"`
	Why   string   `toml:"why"`
}

// Facts is check/facts.toml. A judge can read more fields of its own from the same file.
type Facts struct {
	Faults []Fault `toml:"faults"`
	// Traps look wrong and are right.
	Traps []Fault `toml:"traps"`
	// Accepted are real faults of the library that nobody planted, each with the reason in Why.
	Accepted []Fault `toml:"accepted"`
}

// Facts reads the hidden facts of the task.
func (p Place) Facts() (Facts, error) {
	var f Facts
	_, err := toml.DecodeFile(filepath.Join(p.Check, "facts.toml"), &f)
	return f, err
}

// Before returns a file as the agent found it, also when the agent has made commits.
func (p Place) Before(ctx context.Context, file string) ([]byte, error) {
	return exec.CommandContext(ctx, "git", "-C", p.Repo, "show", cmp.Or(p.Base, "HEAD")+":"+file).Output()
}

// Changed lists the files of the last commit that the agent found.
func (p Place) Changed(ctx context.Context) ([]string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", p.Repo, "show", "--format=", "--name-only", "-z", cmp.Or(p.Base, "HEAD")).Output()
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }), err
}

// Hidden runs the hidden tests of the task and says for each one whether it passed.
func (p Place) Hidden(ctx context.Context) (map[string]bool, error) {
	command := exec.CommandContext(ctx, "sh", filepath.Join(p.Lib, "check.sh"))
	command.Dir, command.Stderr = p.Repo, os.Stderr
	out, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("hidden tests: %w", err)
	}
	return Verdicts(out), nil
}

// Verdicts reads lines of the form "PASS name" and "FAIL name".
func Verdicts(out []byte) map[string]bool {
	found := map[string]bool{}
	lines := bufio.NewScanner(bytes.NewReader(out))
	for lines.Scan() {
		if verdict, name, ok := strings.Cut(lines.Text(), " "); ok && (verdict == "PASS" || verdict == "FAIL") {
			found[name] = verdict == "PASS"
		}
	}
	return found
}

// Print writes a result in the form that the recorder reads.
func Print(w io.Writer, r Result) error {
	for _, c := range r.Counts {
		if c.Name == "" || strings.Contains(c.Name, " ") || c.Right < 0 || c.Right > c.Of {
			return fmt.Errorf("the count %+v is not possible", c)
		}
		if _, err := fmt.Fprintf(w, "COUNT %s %d %d\n", c.Name, c.Right, c.Of); err != nil {
			return err
		}
	}
	for _, c := range r.Checks {
		if c.Name == "" || strings.ContainsAny(c.Name, "\r\n") {
			return fmt.Errorf("the check %q has no name that fits in a line", c.Name)
		}
		if _, err := fmt.Fprintf(w, "%s %s\n", map[bool]string{true: "PASS", false: "FAIL"}[c.Passed], c.Name); err != nil {
			return err
		}
	}
	return nil
}

// Main runs a judge at the places that the recorder uses. The first argument of the program can name the commit Base.
func Main(ctx context.Context, look func(context.Context, Place) (Result, error)) {
	place := Place{Repo: "/work/repo", Check: "/inputs/check", Lib: "/inputs/lib"}
	if len(os.Args) > 1 {
		place.Base = os.Args[1]
	}
	result, err := look(ctx, place)
	if err == nil {
		err = Print(os.Stdout, result)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "judge:", err)
		os.Exit(1)
	}
}
