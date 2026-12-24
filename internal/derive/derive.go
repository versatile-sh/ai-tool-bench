// Package derive rewrites the public raw runs of the two Go linters as the list of sessions a case reads, without changing a number.
package derive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
)

// Name is the file that a derived case reads.
const Name = "sessions.json"

// File is one derived file; Path is relative to the repository.
type File struct {
	Path    string
	Rows    int
	Content []byte
}

type folders map[string]string

type source struct {
	id   string
	read func(folders) ([]any, error)
}

var sources = []source{
	{"vxc-findings", listed(agreed)},
	{"vxc-lint-cold", listed(linted(func(r lintRun) lintPhase { return r.Cold }))},
	{"vxc-lint-edit", listed(linted(func(r lintRun) lintPhase { return r.Edit }))},
	{"vxc-lint-rerun", listed(linted(func(r lintRun) lintPhase { return r.Noop }))},
}

// All reads the pinned sources of every derived case and returns the files they give.
func All(ctx context.Context, root string) ([]File, error) {
	files := make([]File, len(sources))
	for i, s := range sources {
		c, err := manifest.Load(filepath.Join(root, "cases", s.id))
		if err != nil {
			return nil, err
		}
		found := folders{}
		for _, e := range c.Inputs {
			if found[e.Key], err = inputs.Fetch(ctx, e.Key, e.Value); err != nil {
				return nil, fmt.Errorf("%s: %w", s.id, err)
			}
		}
		rows, err := s.read(found)
		if err == nil && len(rows) == 0 {
			err = errors.New("the source holds no rows")
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.id, err)
		}
		content, err := written(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.id, err)
		}
		files[i] = File{Path: "cases/" + s.id + "/" + Name, Rows: len(rows), Content: content}
	}
	return files, nil
}

func listed[T any](read func(folders) ([]T, error)) func(folders) ([]any, error) {
	return func(from folders) ([]any, error) {
		rows, err := read(from)
		out := make([]any, len(rows))
		for i, row := range rows {
			out[i] = row
		}
		return out, err
	}
}

func written(rows []any) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("[\n")
	for i, row := range rows {
		line, err := json.Marshal(row)
		if err != nil {
			return nil, err
		}
		if i > 0 {
			out.WriteString(",\n")
		}
		out.Write(line)
	}
	out.WriteString("\n]\n")
	return out.Bytes(), nil
}

func decoded[T any](file string) ([]T, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var rows []T
	for reader := json.NewDecoder(bytes.NewReader(raw)); ; {
		var row T
		if err := reader.Decode(&row); errors.Is(err, io.EOF) {
			return rows, nil
		} else if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(file), err)
		}
		rows = append(rows, row)
	}
}

func milliseconds(seconds float64) int { return int(math.Round(seconds * 1000)) }
