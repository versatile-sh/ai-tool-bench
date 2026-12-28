package session

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

const sameUSD = 1e-9

var errKeeps = errors.New("a session found text in the cache, but no session of this recording stored any and the estimate of the plan has none, so nobody can say what storing it would have cost")

var errLong = errors.New("a model that costs more for a long prompt was asked, and the requests of the session do not show all that they sent and wrote, so nobody can say what it cost")

// LongPrompt is the price of a whole request that sends more than Over tokens, those of the cache included.
type LongPrompt struct {
	Over  int
	Price Price
}

// LongPrompts returns the models whose price depends on the length of the prompt; the plans have the price of the shorter ones.
func LongPrompts() map[string]LongPrompt {
	return map[string]LongPrompt{
		"claude-haiku-5-5": {Over: 100_000, Price: Price{Input: 0.50, CacheWrite5m: 0.625, CacheWrite1h: 1, CacheRead: 0.05, Output: 2.50}},
	}
}

func (t Tokens) prompt() int { return t.Input + t.CacheWrite5m + t.CacheWrite1h + t.CacheRead }

func (t Tokens) at(price Price) float64 {
	return (float64(t.Input)*price.Input + float64(t.CacheWrite5m)*price.CacheWrite5m + float64(t.CacheWrite1h)*price.CacheWrite1h +
		float64(t.CacheRead)*price.CacheRead + float64(t.Output)*price.Output) / 1e6
}

func (t Tokens) keeps() int { return cmp.Compare(t.CacheWrite1h, t.CacheWrite5m) }

func (r *Recording) price(p *Plan) error {
	var stored Tokens
	for i := range r.Sessions {
		for _, row := range r.Sessions[i].parts() {
			stored = stored.plus(row.Models[r.Model])
		}
	}
	usual := cmp.Or(stored.keeps(), cmp.Compare(p.Estimate.CacheWrite1h, p.Estimate.CacheWrite5m))
	var unknown error
	r.Repriced = 0
	for i := range r.Sessions {
		first, another := &r.Sessions[i], false
		for _, row := range first.parts() {
			keeps := cmp.Or(row.Models[r.Model].keeps(), usual)
			paid, err := p.requests(row, r.Model, 0, keeps)
			alone, _ := p.requests(row, r.Model, row.BorrowedTokens, keeps)
			if row.BorrowedTokens > 0 && keeps == 0 {
				alone, err = nil, errKeeps
			}
			if err != nil {
				unknown = err
			}
			another = settle(&row.CostUSD, paid) || another
			another = settle(&row.AloneUSD, alone) || another
		}
		if another {
			first.addUp()
			r.Repriced++
		}
	}
	return unknown
}

func (p *Plan) requests(row *Row, model string, gift, keeps int) (*float64, error) {
	usd := p.dollars(withoutGift(row.Models, model, gift, keeps))
	if usd == nil || row.Trace == nil {
		return usd, nil
	}
	for name, long := range LongPrompts() {
		asked, dearer := Tokens{}, false
		for i, ask := range row.Trace.Requests {
			if ask.Model != name {
				continue
			}
			used := ask.Tokens
			if asked = asked.plus(used); used.prompt() <= long.Over {
				continue
			}
			if i == 0 && name == model {
				used = used.without(gift, keeps)
			}
			dearer = true
			*usd += used.at(long.Price) - used.at(p.Prices[name])
		}
		said := row.Models[name]
		if asked.Thinking = said.Thinking; said.prompt()-asked.prompt() > long.Over || dearer && asked != said {
			return nil, errLong
		}
	}
	return usd, nil
}

// SentLongPrompt says that a request of the session cost more than the price in the plan, because its prompt was long.
func (row *Row) SentLongPrompt() bool {
	return row.Trace != nil && slices.ContainsFunc(row.Trace.Requests, func(ask Ask) bool {
		long, ok := LongPrompts()[ask.Model]
		return ok && ask.Tokens.prompt() > long.Over
	})
}

func (row *Row) foundAll(model string) bool {
	return slices.ContainsFunc(row.parts(), func(part *Row) bool {
		used := part.Models[model]
		return part.BorrowedTokens > 0 && used.CacheWrite1h+used.CacheWrite5m == 0
	})
}

func (p *Plan) foundAll(rows []Row) string {
	sessions, sides := 0, []string{}
	for _, arm := range p.Arms {
		n := 0
		for i := range rows {
			if rows[i].Arm == arm.Name && rows[i].foundAll(p.Model) {
				n++
			}
		}
		if n > 0 {
			sessions, sides = sessions+n, append(sides, fmt.Sprintf("%s %d", arm.Name, n))
		}
	}
	if sessions == 0 {
		return ""
	}
	return fmt.Sprintf("%d of %d sessions found their whole text in the cache (%s). They are counted at the price of storing it.", sessions, len(rows), strings.Join(sides, ", "))
}

func (p *Plan) dollars(models map[string]Tokens) *float64 {
	if usd, ok := p.Cost(models); ok {
		return &usd
	}
	return nil
}

func settle(saved **float64, now *float64) (another bool) {
	if *saved != nil && now != nil && math.Abs(**saved-*now) < sameUSD || *saved == now {
		return false
	}
	*saved = now
	return true
}

func withoutGift(models map[string]Tokens, model string, gift, keeps int) map[string]Tokens {
	out := maps.Clone(models)
	if t, ok := out[model]; ok {
		out[model] = t.without(gift, keeps)
	}
	return out
}

func (t Tokens) without(gift, keeps int) Tokens {
	if t.CacheRead -= gift; keeps > 0 {
		t.CacheWrite1h += gift
	} else {
		t.CacheWrite5m += gift
	}
	return t
}
