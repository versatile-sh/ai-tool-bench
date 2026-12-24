package audit

type price struct{ fresh, short, long, again, written float64 }

var listPrices = map[string]price{
	"claude-haiku-5-5":  {fresh: 0.10, short: 0.125, long: 0.20, again: 0.01, written: 0.50},
	"claude-opus-5-6":   {fresh: 4, short: 5, long: 8, again: 0.20, written: 20},
	"claude-sonnet-5-6": {fresh: 2, short: 2.50, long: 4, again: 0.10, written: 10},
}

type stores struct{ short, long int }

func storedIn(sessions []recordedSession, model string) (all stores) {
	for _, session := range sessions {
		for _, one := range session.parts() {
			all.short, all.long = all.short+one.Models[model].Short, all.long+one.Models[model].Long
		}
	}
	return all
}

func (s recordedSession) dollars(model string, usual stores) (usd any, known bool) {
	total, priced := 0.0, true
	for _, one := range s.parts() {
		if priced = priced && len(one.Models) > 0; !priced {
			break
		}
		for name, tokens := range one.Models {
			at, listed := listPrices[name]
			priced = priced && listed
			total += float64(tokens.Input)*at.fresh + float64(tokens.Short)*at.short + float64(tokens.Long)*at.long + float64(tokens.Cached)*at.again + float64(tokens.Output)*at.written
		}
		own := stores{one.Models[model].Short, one.Models[model].Long}
		if own.short == own.long {
			own = usual
		}
		if one.Borrowed > 0 && own.short == own.long {
			return nil, false
		}
		store := listPrices[model].long
		if own.short > own.long {
			store = listPrices[model].short
		}
		total += float64(one.Borrowed) * (store - listPrices[model].again)
	}
	if !priced {
		return nil, true
	}
	return total / 1e6, true
}
