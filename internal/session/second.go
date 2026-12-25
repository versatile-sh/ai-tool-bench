package session

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const startPatch = "start.patch"

const applyStart = `set -e
cd /work/repo
git update-index -q --refresh
git apply --index /inputs/task/` + startPatch + `
export GIT_AUTHOR_DATE="2026-01-02T00:00:00Z" GIT_COMMITTER_DATE="2026-01-02T00:00:00Z"
git commit -q -m change
`

const applyHidden = `set -e
cd /work/repo
git apply "/inputs/task/$PATCH"
rm -rf .git
`

const snapshot = `cp .git/index /tmp/index
export GIT_INDEX_FILE=/tmp/index
git add -A
echo "base $(git -c user.name=bench -c user.email=bench@example.com commit-tree "$(git write-tree)" -m base)"
`

func (r *Recorder) begin(ctx context.Context, task Task, dir, command string) (base string, err error) {
	box := sandbox.Box{Work: dir, Inputs: map[string]string{}, Timeout: unhurried}
	if task.Dir != "" {
		if box.Inputs["task"], err = filepath.Abs(task.Dir); err != nil {
			return "", err
		}
	}
	if len(task.Second) == 1 {
		box.Env = map[string]string{"PATCH": task.Second[0].Patch}
	}
	code, err := r.on(task.place)(ctx, box, command+snapshot, func(_ time.Duration, raw []byte) {
		if text, ok := strings.CutPrefix(string(raw), "base "); ok {
			base = text
		}
	})
	return base, must(code, err)
}

type handed struct {
	cell    *cell
	seed    string
	missing []string
}

func (r *Recorder) handOver(ctx context.Context, c *cell) ([]handed, error) {
	out := []handed{}
	for i, s := range c.task.Second {
		next := *c
		next.talk, next.asked, next.task.part, next.task.wording, next.task.Prompt, next.task.Checks, next.task.Person = nil, nil, i+1, "", s.Prompt, s.Checks, nil
		next.task.Second = []Second{s}
		if s.Side == "none" {
			next.arm = r.Plan.Arms[0]
		}
		h := handed{cell: &next, seed: c.work + fmt.Sprintf("-handed-%d", i+1)}
		if err := copyTree(c.seed, h.seed, "repo"); err != nil {
			return nil, err
		}
		for _, pattern := range s.Keep {
			found, err := keep(c.work, h.seed, pattern)
			if err != nil {
				return nil, err
			}
			if !found {
				h.missing = append(h.missing, pattern)
			}
		}
		command := ""
		if s.Patch != "" {
			command = applyHidden
		}
		if _, err := os.Lstat(filepath.Join(h.seed, "repo", ".git")); err != nil || s.Patch != "" {
			command += firstCommit
		}
		if err := os.MkdirAll(filepath.Join(h.seed, "repo"), 0o755); err != nil {
			return nil, err
		}
		var err error
		if next.task.base, err = r.begin(ctx, next.task, h.seed, "set -e\ncd /work/repo\n"+command); err != nil {
			return nil, err
		}
		next.task.Second = nil
		out = append(out, h)
	}
	return out, nil
}

func keep(from, to, pattern string) (found bool, err error) {
	root, err := os.OpenRoot(from)
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	names, err := fs.Glob(root.FS(), pattern)
	if err != nil {
		return false, err
	}
	for _, name := range names {
		dest := filepath.Join(to, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(dest), 0o755), copyTree(filepath.Join(from, name), dest)); err != nil {
			return false, err
		}
	}
	return len(names) > 0, nil
}

func (r *Recorder) continueWith(ctx context.Context, later []handed, row *Row) error {
	for _, h := range later {
		if row.repeat() {
			break
		}
		if err := r.install(ctx, h.cell, h.seed); err != nil {
			return err
		}
		next, err := r.session(ctx, h.cell)
		if err != nil {
			return err
		}
		next.Missing = h.missing
		row.Second = append(row.Second, next)
		if err := os.RemoveAll(h.cell.work); err != nil {
			return err
		}
	}
	for _, h := range later {
		if err := os.RemoveAll(h.seed); err != nil {
			return err
		}
	}
	row.addUp()
	return nil
}

// Sum is a first session together with all that followed it.
type Sum struct {
	Sessions       int      `json:"sessions"`
	CheckBroken    bool     `json:"check_broken,omitempty"`
	Passed         bool     `json:"passed"`
	Tokens         Tokens   `json:"tokens"`
	CostUSD        *float64 `json:"list_price_usd"`
	AloneUSD       *float64 `json:"list_price_alone_usd"`
	BorrowedTokens int      `json:"borrowed_cache_tokens"`
	WallMS         int64    `json:"wall_ms"`
	ModelMS        *int64   `json:"model_ms,omitempty"`
	ThinkingMS     int64    `json:"thinking_ms"`
	ToolMS         int64    `json:"tool_ms"`
	Steps          int      `json:"steps"`
	ToolCalls      int      `json:"tool_calls"`
}

func (row *Row) addUp() {
	if len(row.Second) == 0 {
		return
	}
	row.Sum = new(row.total())
}

func (row *Row) total() Sum {
	zero, none, model := 0.0, 0.0, int64(0)
	out := Sum{Passed: true, CostUSD: &zero, AloneUSD: &none, ModelMS: &model}
	for _, part := range row.parts() {
		out.Sessions++
		out.Passed = out.Passed && part.Passed
		out.CheckBroken = out.CheckBroken || part.CheckBroken != ""
		out.Tokens = out.Tokens.plus(part.Tokens)
		out.CostUSD, out.AloneUSD = both(out.CostUSD, part.CostUSD), both(out.AloneUSD, part.AloneUSD)
		out.ModelMS = both(out.ModelMS, part.ModelMS)
		out.BorrowedTokens += part.BorrowedTokens
		out.WallMS, out.ThinkingMS, out.ToolMS = out.WallMS+part.WallMS, out.ThinkingMS+part.ThinkingMS, out.ToolMS+part.ToolMS
		out.Steps, out.ToolCalls = out.Steps+part.Steps, out.ToolCalls+part.ToolCalls
	}
	return out
}

func both[N int64 | float64](a, b *N) *N {
	if a == nil || b == nil {
		return nil
	}
	sum := *a + *b
	return &sum
}

func (row *Row) parts() []*Row {
	out := []*Row{row}
	for i := range row.Second {
		out = append(out, &row.Second[i])
	}
	return out
}

func (row *Row) repeat() bool {
	for _, part := range row.parts() {
		if part.Status.Repeat() {
			return true
		}
	}
	return false
}

func (row *Row) charged() float64 {
	usd := 0.0
	for _, part := range row.parts() {
		usd += part.ChargedUSD
	}
	return usd
}
