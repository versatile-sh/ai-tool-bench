// Command new-forms-table counts the answers of a complete recording of sessions/new-forms and holds each short form against the limit.
// With -open it prints the answers that readers have to judge, without their side.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/pairs"
)

var test = pairs.Test{
	Plan: "sessions/new-forms.toml", Size: "final", Plain: "no-tool", Short: "new-form",
	Kinds: []string{"search", "history", "paths", "joined"}, Kind: kind,
	MostLost: 2, LeastArrived: 31,
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := test.Main(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func kind(output string) string {
	switch {
	case output == "joined":
		return output
	case strings.HasPrefix(output, "git log"):
		return "history"
	case output == "git ls-files" || output == "grep -l":
		return "paths"
	}
	return "search"
}
