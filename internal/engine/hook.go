package engine

import (
	"context"
	"fmt"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	question    = "AIBENCH_COMMAND"
	askTheHook  = ` "$` + question + `" 2>/dev/null`
	cannotStart = 126
)

// Commands returns what each arm runs for one item and what the hook of an arm answered.
// Without an answer the agent runs the original command, so the arm does too.
func (r *Bench) Commands(ctx context.Context, item manifest.Item) (commands, answers result.Ordered[string], err error) {
	commands = r.Case.Commands(item)
	for _, arm := range r.Arms {
		if arm.Hook == "" {
			continue
		}
		raw, _ := commands.Get(arm.Name)
		answer, code, err := r.stable(ctx, job{command: arm.Hook + askTheHook, env: map[string]string{question: raw}})
		if err != nil {
			return nil, nil, fmt.Errorf("hook of %s: %w", arm.Name, err)
		}
		if code >= cannotStart {
			return nil, nil, fmt.Errorf("hook of %s did not run (exit %d)", arm.Name, code)
		}
		answer = strings.TrimSpace(answer)
		answers.Set(arm.Name, answer)
		if answer != "" {
			commands.Set(arm.Name, answer)
		}
	}
	return commands, answers, nil
}
