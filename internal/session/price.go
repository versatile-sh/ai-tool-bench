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

func (t Tokens) keeps() int { return cmp.Compare(t.CacheWrite1h, t.CacheWrite5m) }

func (r *Recording) price(p *Plan) error {
	var stored Tokens
	for i := range r.Sessions {
		for _, row := range r.Sessions[i].parts() {
			stored = stored.plus(row.Models[r.Model])
		}
	}
	usual := cmp.Or(stored.keeps(), cmp.Compare(p.Estimate.CacheWrite1h, p.Estimate.CacheWrite5m))
	var err error
	r.Repriced = 0
	for i := range r.Sessions {
		first, another := &r.Sessions[i], false
		for _, row := range first.parts() {
			keeps := cmp.Or(row.Models[r.Model].keeps(), usual)
			alone := p.dollars(withoutGift(row.Models, r.Model, row.BorrowedTokens, keeps))
			if row.BorrowedTokens > 0 && keeps == 0 {
				alone, err = nil, errKeeps
			}
			another = settle(&row.CostUSD, p.dollars(row.Models)) || another
			another = settle(&row.AloneUSD, alone) || another
		}
		if another {
			first.addUp()
			r.Repriced++
		}
	}
	return err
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
		if t.CacheRead -= gift; keeps > 0 {
			t.CacheWrite1h += gift
		} else {
			t.CacheWrite5m += gift
		}
		out[model] = t
	}
	return out
}
