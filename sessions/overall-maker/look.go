package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"regexp"
	"strings"
)

const (
	aPart = "commit"
	aLink = "120000"
)

var (
	errParts = errors.New("it has parts from other repositories")
	errForAI = errors.New("it has instructions for an AI agent")
	errNames = errors.New("it has links or names with a space")
	errHoles = errors.New("it is about attacks or holes in security")

	attacks = regexp.MustCompile(`(?i)pentest|penetration|\bhack(ing|ers?)?\b|exploit|bug.?bounty|red.?team|reverse.?(skill|engineer)|malware|\brecon\b|offensive|vulnerabilit|\bkali\b|phish|brute`)
)

func harmless(ctx context.Context, name string) error {
	about, err := exec.CommandContext(ctx, "gh", "api", "repos/"+name, "--jq", `.full_name + " " + (.description // "") + " " + (.topics | join(" "))`).Output()
	if err != nil {
		return errors.New("GitHub does not answer")
	}
	if attacks.Match(about) {
		return errHoles
	}
	return nil
}

func refused(file string, part, link bool) error {
	switch {
	case part:
		return errParts
	case path.Base(file) == "CLAUDE.md" || strings.HasPrefix(file, ".claude/") || file == "AGENTS.md" || file == ".mcp.json":
		return errForAI
	case link || strings.ContainsAny(file, "\" "):
		return errNames
	}
	return nil
}

func look(ctx context.Context, name, commit string) error {
	files, err := filesOf(ctx, name, commit)
	if err != nil {
		return err
	}
	code := 0
	for _, f := range files {
		if f.Type == "tree" {
			continue
		}
		if err := refused(f.Path, f.Type == aPart, f.Mode == aLink); err != nil {
			return err
		}
		if path.Ext(f.Path) == ".go" {
			code++
		}
	}
	if code < fewest {
		return fmt.Errorf("%d files of Go", code)
	}
	return nil
}
