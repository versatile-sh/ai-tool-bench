package audit

import (
	"fmt"
	"maps"
	"slices"
)

type price struct{ fresh, short, long, again, written float64 }

var listPrices = map[string]price{
	"claude-haiku-5-5":  {fresh: 0.10, short: 0.125, long: 0.20, again: 0.01, written: 0.50},
	"claude-opus-5-6":   {fresh: 4, short: 5, long: 8, again: 0.20, written: 20},
	"claude-sonnet-5-6": {fresh: 2, short: 2.50, long: 4, again: 0.10, written: 10},
}

type longPrice struct {
	most int
	price
}

var longPrices = map[string]longPrice{
	"claude-haiku-5-5": {100_000, price{fresh: 0.50, short: 0.625, long: 1, again: 0.05, written: 2.50}},
}

func (p price) of(t recordedTokens) float64 {
	return float64(t.Input)*p.fresh + float64(t.Short)*p.short + float64(t.Long)*p.long + float64(t.Cached)*p.again + float64(t.Output)*p.written
}

func priceOfRequest(request recordedRequest) price {
	if long, ok := longPrices[request.Model]; ok && request.Tokens.read() > long.most {
		return long.price
	}
	return listPrices[request.Model]
}

func (s recordedSession) priceOf(model string, all recordedTokens) (usd float64, known bool) {
	at, listed := listPrices[model]
	long, two := longPrices[model]
	if !two || all.read() <= long.most {
		return at.of(all), listed
	}
	if s.Trace == nil {
		return 0, false
	}
	var seen recordedTokens
	higher := false
	for _, request := range s.Trace.Requests {
		if request.Model == model {
			is := priceOfRequest(request)
			higher = higher || is != at
			seen.add(request.Tokens)
			usd += is.of(request.Tokens)
		}
	}
	if !higher {
		return at.of(all), all.read()-seen.read() <= long.most
	}
	seen.Reason = all.Reason
	return usd, seen == all
}

func (s recordedSession) firstPrice(model string) price {
	if s.Trace != nil && len(s.Trace.Requests) > 0 && s.Trace.Requests[0].Model == model {
		return priceOfRequest(s.Trace.Requests[0])
	}
	return listPrices[model]
}

type stores struct{ short, long int }

func storedIn(sessions []recordedSession, model string) (all stores) {
	for _, session := range sessions {
		for _, one := range session.parts() {
			used := one.used()[model]
			all.short, all.long = all.short+used.Short, all.long+used.Long
		}
	}
	return all
}

func (s recordedSession) dollars(model string, usual stores) (usd, warm any, known bool) {
	total, gift, priced := 0.0, 0.0, true
	for _, one := range s.parts() {
		used := one.used()
		if priced = priced && len(used) > 0; !priced {
			break
		}
		for name, tokens := range used {
			usd, listed := one.priceOf(name, tokens)
			priced = priced && listed
			total += usd
		}
		own := stores{used[model].Short, used[model].Long}
		if own.short == own.long {
			own = usual
		}
		if one.Borrowed > 0 && own.short == own.long {
			return nil, nil, false
		}
		first := one.firstPrice(model)
		store := first.long
		if own.short > own.long {
			store = first.short
		}
		gift += float64(one.Borrowed) * (store - first.again)
	}
	if !priced {
		return nil, nil, true
	}
	return (total + gift) / 1e6, total / 1e6, true
}

func (s recordedSession) used() map[string]recordedTokens {
	counted := s.requested()
	if len(s.Models) == 0 || len(counted) == 0 {
		return s.Models
	}
	all := maps.Clone(s.Models)
	maps.Copy(all, counted)
	return all
}

func (s recordedSession) requested() map[string]recordedTokens {
	if s.Trace == nil || slices.ContainsFunc(s.Trace.Requests, func(r recordedRequest) bool { return r.Helper }) {
		return nil
	}
	out := map[string]recordedTokens{}
	for _, request := range s.Trace.Requests {
		sum := out[request.Model]
		sum.add(request.Tokens)
		out[request.Model] = sum
	}
	for model := range s.brokeOff() {
		sum, said := out[model], s.Models[model]
		sum.Output, sum.Reason = max(sum.Output, said.Output), max(sum.Reason, said.Reason)
		out[model] = sum
	}
	return out
}

func (s recordedSession) brokeOff() map[string]bool {
	out := map[string]bool{}
	for i := 1; i < len(s.Trace.Requests); i++ {
		if before := s.Trace.Requests[i-1]; s.Trace.Requests[i].Retries > 0 && before.Model != "" && before.Tokens.Output == 0 {
			out[before.Model] = true
		}
	}
	return out
}

func (a *auditor) totalsOfRequests(sessions []recordedSession) {
	for _, session := range sessions {
		for _, one := range session.parts() {
			counted := one.requested()
			if len(counted) == 0 {
				continue
			}
			if len(one.brokeOff()) > 0 {
				a.report.unchecked("an answer broke off, and only the agent knows how much of it was written")
			}
			var all recordedTokens
			for model, tokens := range counted {
				all.add(tokens)
				a.sameTokens(session.place()+", "+model, one.Models[model], tokens)
			}
			a.sameTokens(session.place(), one.Tokens, all)
		}
	}
}

func (a *auditor) sameTokens(where string, published, counted recordedTokens) {
	for kind, both := range map[string][2]int{
		"input": {published.Input, counted.Input}, "cache_write_5m": {published.Short, counted.Short}, "cache_write_1h": {published.Long, counted.Long},
		"cache_read": {published.Cached, counted.Cached}, "output": {published.Output, counted.Output}, "thinking": {published.Reason, counted.Reason},
	} {
		a.report.verify(both[0] == both[1], "recording.json, "+where+": "+kind+" of all requests", fmt.Sprint(both[0]), fmt.Sprint(both[1]))
	}
}
