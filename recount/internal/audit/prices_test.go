package audit

import (
	"math"
	"testing"
)

func TestALongPromptHasItsOwnPrice(t *testing.T) {
	t.Parallel()
	const haiku = "claude-haiku-5-5"
	ask := func(model string, cached, output int) recordedRequest {
		return recordedRequest{Model: model, Tokens: recordedTokens{Input: 10_000, Short: 20_000, Long: 30_000, Cached: cached, Output: output}}
	}
	short, long, sonnet := ask(haiku, 40_000, 1_000), ask(haiku, 40_001, 1_000), ask("claude-sonnet-5-6", 340_000, 1_000)
	for name, one := range map[string]struct {
		requests   []recordedRequest
		unseen     recordedTokens
		gift       int
		usd, alone float64
		known      bool
	}{
		"as long as the lower price goes": {[]recordedRequest{short}, recordedTokens{}, 0, 0.0104, 0.0104, true},
		"one token more":                  {[]recordedRequest{long}, recordedTokens{}, 0, 0.05200005, 0.05200005, true},
		"one on each side":                {[]recordedRequest{short, long}, recordedTokens{}, 0, 0.06240005, 0.06240005, true},
		"a gift in a long prompt":         {[]recordedRequest{long, short}, recordedTokens{}, 40_000, 0.06240005, 0.10040005, true},
		"a gift in a short prompt":        {[]recordedRequest{short, long}, recordedTokens{}, 40_000, 0.06240005, 0.07000005, true},
		"a lost answer":                   {[]recordedRequest{long}, recordedTokens{Output: 5}, 0, 0, 0, false},
		"room for a long one":             {[]recordedRequest{short}, recordedTokens{Input: 100_001}, 0, 0, 0, false},
		"no room for a long one":          {[]recordedRequest{short}, recordedTokens{Input: 100_000}, 0, 0.0204, 0.0204, true},
		"a model with a single price":     {[]recordedRequest{sonnet}, recordedTokens{}, 0, 0.234, 0.234, true},
	} {
		model, said := one.requests[0].Model, one.unseen
		for i := range one.requests {
			said.add(one.requests[i].Tokens)
		}
		helper := recordedRequest{Helper: true}
		session := recordedSession{Borrowed: one.gift, Models: map[string]recordedTokens{model: said}, Trace: &recordedTrace{Requests: append(one.requests, helper)}}
		alone, usd, _ := session.dollars(model, stores{})
		if !one.known {
			if alone != nil || usd != nil {
				t.Errorf("%s: %v and %v", name, usd, alone)
			}
			continue
		}
		got, first := usd.(float64), alone.(float64)
		if math.Abs(got-one.usd) > 1e-9 || math.Abs(first-one.alone) > 1e-9 {
			t.Errorf("%s: %v and %v, want %v and %v", name, got, first, one.usd, one.alone)
		}
	}
}
