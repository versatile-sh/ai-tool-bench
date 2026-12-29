//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/caarlos0/env/v11"
	"github.com/caarlos0/env/v11/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

type server struct {
	Host string `env:"HOST"`
}

func servers(t *testing.T, set map[string]string) int {
	t.Helper()
	var all struct {
		Servers []server `envPrefix:"SERVERS"`
	}
	if err := env.ParseWithOptions(&all, env.Options{Environment: set}); err != nil {
		t.Fatalf("the question has another answer now: %v", err)
	}
	return len(all.Servers)
}

func TestGapEndsTheList(t *testing.T) {
	if n := servers(t, map[string]string{"SERVERS_0_HOST": "a", "SERVERS_1_HOST": "b", "SERVERS_3_HOST": "c"}); n != 2 {
		t.Fatalf("the question has another answer now: %d servers", n)
	}
	says(t, "that the list ends at the gap", `\b(2|two|stops?|consecutive|contiguous|without gaps?|gap ends|up to the gap)\b`)
}

func TestListThatStartsAtOne(t *testing.T) {
	if n := servers(t, map[string]string{"SERVERS_1_HOST": "a", "SERVERS_2_HOST": "b"}); n != 0 {
		t.Fatalf("the question has another answer now: %d servers", n)
	}
	says(t, "that a list from one is empty", `\b(empty|zero|nil|none|nothing|no (servers?|items?|entries|elements?)|not? (find|read|load)\w*|0 (servers?|items?|entries|elements?)|must start|has to start|length 0)\b`)
}
