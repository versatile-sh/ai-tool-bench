package docs

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/ceiling"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

type priceParts struct {
	Read      float64 `json:"read_pct"`
	Written   float64 `json:"written_pct"`
	Beginning float64 `json:"beginning_pct"`
	Reasoning float64 `json:"reasoning_pct"`
}

func (p priceParts) sum() float64 { return p.Read + p.Written + p.Beginning + p.Reasoning }

func (p priceParts) of(paid float64, places float64) priceParts {
	share := func(usd float64) float64 {
		return math.Round(100*usd/paid*math.Pow(10, places)) / math.Pow(10, places)
	}
	return priceParts{share(p.Read), share(p.Written), share(p.Beginning), share(p.Reasoning)}
}

func sentTokens(t session.Tokens) float64 {
	return float64(t.Input + t.CacheWrite5m + t.CacheWrite1h + t.CacheRead)
}

func partsOfTheSession(asked []session.Ask, price session.Price) priceParts {
	first := asked[0].Tokens
	is := priceParts{Beginning: float64(first.Input)*price.Input + float64(first.CacheWrite5m)*price.CacheWrite5m +
		float64(first.CacheWrite1h)*price.CacheWrite1h + float64(first.CacheRead)*price.CacheRead +
		sentTokens(first)*price.CacheRead*float64(len(asked)-1)}
	for i, one := range asked {
		thought, wrote, keep := float64(one.Tokens.Thinking), float64(one.Tokens.Output-one.Tokens.Thinking), 0.0
		if i+1 < len(asked) {
			next := asked[i+1].Tokens
			if keep = price.CacheWrite5m; next.CacheWrite1h > 0 {
				keep = price.CacheWrite1h
			}
			keep += price.CacheRead * float64(len(asked)-i-2)
			is.Read += max(0, sentTokens(next)-sentTokens(one.Tokens)-thought-wrote) * keep
		}
		is.Reasoning += thought * (price.Output + keep)
		is.Written += wrote * (price.Output + keep)
	}
	return priceParts{is.Read / 1e6, is.Written / 1e6, is.Beginning / 1e6, is.Reasoning / 1e6}
}

func (p priceParts) withoutGift(tokens int, price session.Price) priceParts {
	p.Beginning += float64(tokens) * (price.CacheWrite1h - price.CacheRead) / 1e6
	return p
}

type spent struct {
	parts    priceParts
	paid     float64
	sessions int
}

func (s *spent) add(one priceParts, usd float64) {
	s.parts = priceParts{s.parts.Read + one.Read, s.parts.Written + one.Written, s.parts.Beginning + one.Beginning, s.parts.Reasoning + one.Reasoning}
	s.paid, s.sessions = s.paid+usd, s.sessions+1
}

func partsOfThePrice(t *testing.T, recording, side string) (alone, gift spent) {
	t.Helper()
	rows, price := pricesOf(t, recording)
	for _, row := range rows {
		if row.Arm != side {
			continue
		}
		one := partsOfTheSession(row.Trace.Requests, price)
		alone.add(one.withoutGift(row.BorrowedTokens, price), *row.AloneUSD)
		gift.add(one, *row.CostUSD)
	}
	return alone, gift
}

func priceTable(t *testing.T) string {
	t.Helper()
	var stored []ceiling.Recording
	load(t, ceiling.File, &stored)
	out := []string{"| Recording | Jobs | Sessions | The agent read | The model wrote | The beginning | Reasoning |", "|---|---|---|---|---|---|---|"}
	for _, one := range stored {
		alone, gift := partsOfThePrice(t, one.Case, one.Side)
		a, b := alone.parts.of(alone.paid, 0), gift.parts.of(gift.paid, 0)
		out = append(out, fmt.Sprintf("| `%s` | %s | %d | %.0f%% (%.0f%%) | %.0f%% (%.0f%%) | %.0f%% (%.0f%%) | %.0f%% (%.0f%%) |",
			one.Case, kinds[one.Case], alone.sessions, a.Read, b.Read, a.Written, b.Written, a.Beginning, b.Beginning, a.Reasoning, b.Reasoning))
	}
	return strings.Join(out, "\n")
}

func TestThePartsOfAPriceAddUpToIt(t *testing.T) {
	names, all := counts(t)
	var stored []ceiling.Recording
	load(t, ceiling.File, &stored)
	for i, one := range stored {
		alone, gift := partsOfThePrice(t, one.Case, one.Side)
		counted := all[names[i]]
		for name, by := range map[string]struct {
			spent
			price float64
		}{"the published price": {alone, counted.price}, "the price with the gift": {gift, counted.gift}} {
			if off := by.parts.sum()/by.paid - 1; math.Abs(off) > 0.001 {
				t.Errorf("%s: the four parts are %.2f%% away from %s", one.Case, 100*off, name)
			}
			if off := by.parts.Read/by.paid - counted.read/by.price; math.Abs(off) > 0.002 {
				t.Errorf("%s, %s: the agent read %.1f%% by its requests and %.1f%% by its commands", one.Case, name, 100*by.parts.Read/by.paid, 100*counted.read/by.price)
			}
		}
	}
}

func TestThePartsOfASmallSession(t *testing.T) {
	price := session.Price{Input: 2, CacheWrite5m: 2.5, CacheWrite1h: 4, CacheRead: 0.10, Output: 10}
	asked := []session.Ask{
		{Tokens: session.Tokens{CacheWrite1h: 1000, Output: 100, Thinking: 40}},
		{Tokens: session.Tokens{CacheRead: 1000, CacheWrite1h: 600, Output: 50}},
		{Tokens: session.Tokens{CacheRead: 1600, CacheWrite1h: 250, Output: 10}},
	}
	got := partsOfTheSession(asked, price)
	want := priceParts{
		Read:      (500*(4+0.10) + 200*4) / 1e6,
		Written:   (60*(10+4+0.10) + 50*(10+4) + 10*10) / 1e6,
		Beginning: (1000*4 + 1000*0.10*2) / 1e6,
		Reasoning: 40 * (10 + 4 + 0.10) / 1e6,
	}
	for name, pair := range map[string][2]float64{"read": {got.Read, want.Read}, "written": {got.Written, want.Written}, "beginning": {got.Beginning, want.Beginning}, "reasoning": {got.Reasoning, want.Reasoning}} {
		if math.Abs(pair[0]-pair[1]) > 1e-12 {
			t.Errorf("%s: %g, want %g", name, pair[0], pair[1])
		}
	}
	paid := ((1000+600+250)*4 + (1000+1600)*0.10 + (100+50+10)*10) / 1e6
	if math.Abs(got.sum()-paid) > 1e-12 {
		t.Errorf("the parts are %g, the session costs %g", got.sum(), paid)
	}
	asked[0].Tokens.CacheWrite1h, asked[0].Tokens.CacheRead = 300, 700
	if alone := partsOfTheSession(asked, price).withoutGift(700, price); math.Abs(alone.Beginning-want.Beginning) > 1e-12 || math.Abs(alone.sum()-paid) > 1e-12 {
		t.Errorf("with 700 tokens that another session stored, the beginning is %g and the session costs %g", alone.Beginning, alone.sum())
	}
}
