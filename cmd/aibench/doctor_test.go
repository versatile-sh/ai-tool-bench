package main

import (
	"slices"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/doctor"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestTheDoctorLooksAtWhatThisPlanNeeds(t *testing.T) {
	inputs.UseCache(t.TempDir())
	t.Cleanup(func() { inputs.UseCache("") })
	root, err := repo.Root()
	if err != nil {
		t.Fatal(err)
	}
	host := doctor.Host{}
	list, err := toRecord(t.Context(), &host, root, "sessions/skills/unslop/plan.toml")
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, in := range list {
		names = append(names, in.Key)
	}
	if !slices.Equal(names, []string{"claude", "go", "skill"}) {
		t.Errorf("the plan needs %v", names)
	}
	if host.Sides != 3 || host.Licence != "CLAUDE_CODE_OAUTH_TOKEN" || host.Key != "ANTHROPIC_API_KEY" {
		t.Errorf("%d sides, and a sign-in in %s or %s", host.Sides, host.Licence, host.Key)
	}
	if need := host.Needs; need.Together <= 0 || need.Together != need.Largest || len(need.Unmeasured) > 0 {
		t.Errorf("the downloads take %+v", need)
	}
}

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
