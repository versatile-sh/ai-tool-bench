package main

import (
	"slices"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestEachServerIsAskedOnce(t *testing.T) {
	inputs.UseCache(t.TempDir())
	t.Cleanup(func() { inputs.UseCache("") })
	sum := "0123456789012345678901234567890123456789012345678901234567890123"
	got := missing(result.Ordered[result.Input]{
		{Key: "b", Value: result.Input{Kind: "file", URL: "https://two.example/b", SHA256: sum}},
		{Key: "a", Value: result.Input{Kind: "file", URL: "https://one.example/a", SHA256: sum}},
		{Key: "c", Value: result.Input{Kind: "file", URL: "https://two.example/c", SHA256: sum}},
	})
	if !slices.Equal(got, []string{"one.example", "two.example"}) {
		t.Errorf("got %v", got)
	}
}
