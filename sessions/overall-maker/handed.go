package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const together = 16

// Handed is one file that a job hands over, from a project of its own.
type Handed struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Input  string `json:"input"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`

	text string
}

var plainPath = regexp.MustCompile(`^[\w./@+-]+$`)

func firstBy(seed string, names []string) []string {
	hash := func(name string) string {
		sum := sha256.Sum256([]byte(seed + " " + name))
		return hex.EncodeToString(sum[:])
	}
	return slices.SortedFunc(slices.Values(names), func(a, b string) int { return strings.Compare(hash(a), hash(b)) })
}

func filesOf(ctx context.Context, name, commit string) (files []listedFile, err error) {
	raw, err := exec.CommandContext(ctx, "gh", "api", "repos/"+name+"/git/trees/"+commit+"?recursive=1").Output()
	if err != nil {
		return nil, errors.New("GitHub does not answer")
	}
	var got struct{ Tree []listedFile }
	return got.Tree, errors.Join(err, json.Unmarshal(raw, &got))
}

type listedFile struct {
	Path, Mode, Type string
	Size             int
}

func headOf(ctx context.Context, name string) (string, error) {
	head, err := exec.CommandContext(ctx, "git", "ls-remote", "https://github.com/"+name, "HEAD").Output()
	if err != nil || len(head) < 40 {
		return "", errors.New("GitHub does not answer")
	}
	return string(head[:40]), nil
}

func (m *maker) hand(ctx context.Context, kind form, count int, taken map[string]bool) ([]Handed, error) {
	raw, err := os.ReadFile(filepath.Join(m.dir, "..", "flavors-confirm", "search.json"))
	var list []listed
	if err := errors.Join(err, json.Unmarshal(raw, &list)); err != nil {
		return nil, err
	}
	names := []string{}
	for _, one := range list {
		if _, short, _ := strings.Cut(one.Name, "/"); slices.Contains(permitted, one.Licence) && !slices.Contains(m.barred, letters(short)) && !taken[letters(short)] {
			names = append(names, one.Name)
		}
	}
	out := []Handed{}
	for _, h := range m.handed {
		if h.Kind != kind.name || harmless(ctx, h.Name) != nil {
			continue
		}
		if _, err := h.job(ctx, kind, 0); err == nil {
			out = append(out, h)
		}
	}
	for group := range slices.Chunk(firstBy("overall", names), together) {
		if len(out) >= count || ctx.Err() != nil {
			break
		}
		found := make([]Handed, len(group))
		var all sync.WaitGroup
		for n, name := range group {
			all.Go(func() {
				if one, err := fromProject(ctx, kind, name); err == nil && harmless(ctx, name) == nil {
					found[n] = one
				}
			})
		}
		all.Wait()
		for _, one := range found {
			if one.Name != "" && !taken[letters(path.Base(one.Name))] {
				out = append(out, one)
				taken[letters(path.Base(one.Name))] = len(out) <= count
			}
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if len(out) < count {
		return nil, fmt.Errorf("only %d files of the kind %s", len(out), kind.name)
	}
	for n := range out {
		out[n].Input = fmt.Sprintf("%s_%d", kind.name, n+1)
	}
	return out[:count], nil
}

func fromProject(ctx context.Context, kind form, name string) (h Handed, err error) {
	commit, err := headOf(ctx, name)
	if err != nil {
		return h, err
	}
	files, err := filesOf(ctx, name, commit)
	if err != nil {
		return h, err
	}
	fitting := []string{}
	for _, f := range files {
		if strings.HasSuffix(f.Path, kind.ending) && f.Size >= kind.least && f.Size <= kind.most && plainPath.MatchString(f.Path) && f.Mode != aLink {
			fitting = append(fitting, f.Path)
		}
	}
	for n, file := range firstBy(name, fitting) {
		if n == mostTries {
			break
		}
		url := "https://raw.githubusercontent.com/" + name + "/" + commit + "/" + file
		raw, err := exec.CommandContext(ctx, "curl", "-fsSL", "--max-time", "60", url).Output()
		if err != nil {
			return h, err
		}
		if !utf8.Valid(raw) || kind.ask(string(raw)) == nil {
			continue
		}
		sum := sha256.Sum256(raw)
		return Handed{Name: name, Kind: kind.name, URL: url, SHA256: hex.EncodeToString(sum[:]), text: string(raw)}, nil
	}
	return h, errNone
}

func (h Handed) job(ctx context.Context, kind form, turn int) (job, error) {
	if h.text == "" {
		dir, err := inputs.Fetch(ctx, h.Input, result.Input{Kind: "file", URL: h.URL, SHA256: h.SHA256})
		if err != nil {
			return job{}, err
		}
		raw, err := os.ReadFile(filepath.Join(dir, h.Input))
		if err != nil {
			return job{}, err
		}
		h.text = string(raw)
	}
	qs := kind.ask(h.text)
	if qs == nil {
		return job{}, fmt.Errorf("%s: %w", h.URL, errNone)
	}
	made := one(kind.name, path.Base(h.URL), fmt.Sprintf(pick(turn, kind.intros...), path.Base(h.URL)), qs...)
	made.kind, made.from, made.input = kind.name, h.Name, h.Input
	return made, nil
}
