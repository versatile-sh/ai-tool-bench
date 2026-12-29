//go:build dry

package again_test

import (
	"path/filepath"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

// Every side of every job starts from the talk that was recorded for it, with the store of ai-memory filled again.
func TestDryEverySideStartsFromItsRecordedTalk(t *testing.T) {
	p, err := session.Load(t.Context(), filepath.Join("..", "again.toml"), inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range p.Queue {
		t.Run(task.ID, func(t *testing.T) {
			if err := earlier.Check(task.Dir, p.Model, p.AgentRelease); err != nil {
				t.Fatal(err)
			}
			if err := (&session.Recorder{Plan: p, Engine: session.Containers, Fetch: inputs.Fetch}).Rehearse(t.Context(), task); err != nil {
				t.Fatal(err)
			}
		})
	}
}
