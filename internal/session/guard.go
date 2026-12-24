package session

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const shortestSecret = 8

// ErrSecret means that something about to be written holds the value of a passed variable.
var ErrSecret = errors.New("holds the value of a secret variable")

// Guard keeps the values of the passed variables out of every file and message.
type Guard struct {
	forms [][]byte
}

// NewGuard reads the named variables and refuses one that is missing or too short to be searched for.
func NewGuard(names []string, lookup func(string) (string, bool)) (*Guard, error) {
	g := &Guard{}
	for _, name := range names {
		value, _ := lookup(name)
		if len(value) < shortestSecret {
			return nil, fmt.Errorf("%s is not set or shorter than %d characters", name, shortestSecret)
		}
		g.add(value)
	}
	return g, nil
}

func (g *Guard) add(value string) {
	quoted, err := json.Marshal(value)
	if err != nil {
		quoted = []byte(value)
	}
	reversed := []byte(value)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	g.forms = append(g.forms, []byte(value), bytes.Trim(quoted, `"`), reversed, []byte(hex.EncodeToString([]byte(value))))
	for shift := range 3 {
		if len(value)-shift < shortestSecret {
			continue
		}
		whole := (len(value) - shift) / 3 * 3
		core := []byte(value[shift : shift+whole])
		g.forms = append(g.forms, []byte(base64.StdEncoding.EncodeToString(core)), []byte(base64.URLEncoding.EncodeToString(core)))
	}
}

// Check returns ErrSecret when the bytes hold a secret, plain or in a common encoding.
func (g *Guard) Check(raw []byte) error {
	for _, form := range g.forms {
		if bytes.Contains(raw, form) {
			return ErrSecret
		}
	}
	return nil
}

// InStream also joins the pieces a model writes, so a secret cut into several events is found.
func (g *Guard) InStream(lines [][]byte) bool {
	joined := map[string]*strings.Builder{}
	for _, line := range lines {
		if g.Check(line) != nil {
			return true
		}
		var piece struct {
			Event struct {
				Delta map[string]any `json:"delta"`
			} `json:"event"`
		}
		if json.Unmarshal(line, &piece) != nil {
			continue
		}
		for _, field := range []string{"text", "partial_json", "thinking"} {
			if text, ok := piece.Event.Delta[field].(string); ok {
				if joined[field] == nil {
					joined[field] = &strings.Builder{}
				}
				joined[field].WriteString(text)
			}
		}
	}
	for _, text := range joined {
		if g.Check([]byte(text.String())) != nil {
			return true
		}
	}
	return false
}

// Redact makes a message safe to show or keep.
func (g *Guard) Redact(text string) string {
	raw := []byte(text)
	for _, form := range g.forms {
		raw = bytes.ReplaceAll(raw, form, []byte("[secret]"))
	}
	return string(raw)
}

// Write replaces a file in one step, and only when it holds no secret.
func (g *Guard) Write(path string, raw []byte) error {
	if err := g.Check(raw); err != nil {
		return fmt.Errorf("%s was not written: it %w", filepath.Base(path), err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	partial := path + ".partial"
	if err := os.WriteFile(partial, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(partial, path)
}
