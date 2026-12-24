package session

const (
	fewestCached = 512
	fiveMinutes  = 5 * 60 * 1000
	oneHour      = 60 * 60 * 1000
)

// The reasons for a break. All but the last one can be seen before the model answers.
const (
	Shortened    = "the agent shortened the talk"
	OtherAnswers = "another model answered"
	TooShort     = "the request before was too short to be stored"
	Expired      = "the pause was longer than the cache lives"
	StartChanged = "the beginning changed"
)

// Break is a request that did not find everything it shares with the request before.
type Break struct {
	// Request counts all requests of the trace from 1.
	Request  int    `json:"request"`
	Expected int    `json:"expected_tokens"`
	Found    int    `json:"found_tokens"`
	Reason   string `json:"reason"`
}

// Forecast compares, for one session, what each request should find in the cache with what the API reported.
type Forecast struct {
	// Kept and Broken are the requests that were expected to find the whole shared beginning, or not.
	Kept, Broken int
	// Agreed counts those that did as expected, and More those that found more than this session had stored.
	Agreed, More int
	Breaks       []Break
}

// Forecast looks at every request of the main talk after the first one.
func (t *Trace) Forecast() Forecast {
	out, before := Forecast{}, -1
	for i, ask := range t.Requests {
		if ask.Helper || len(ask.Blocks) == 0 && ask.FirstTokenMS == nil {
			continue
		}
		if before >= 0 {
			out.judge(i, &t.Requests[before], &t.Requests[i])
		}
		before = i
	}
	return out
}

func (f *Forecast) judge(i int, before, now *Ask) {
	stored := before.Tokens.CacheRead + before.Tokens.CacheWrite5m + before.Tokens.CacheWrite1h
	reason := lost(before, now)
	broke := now.Tokens.CacheRead < stored
	if reason == "" {
		f.Kept++
	} else {
		f.Broken++
	}
	if broke == (reason != "") {
		f.Agreed++
	}
	if now.Tokens.CacheRead > stored {
		f.More++
	}
	if broke {
		if reason == "" {
			reason = StartChanged
		}
		f.Breaks = append(f.Breaks, Break{i + 1, stored, now.Tokens.CacheRead, reason})
	}
}

func lost(before, now *Ask) string {
	lives := int64(oneHour)
	if before.Tokens.CacheWrite5m > 0 {
		lives = fiveMinutes
	}
	all := before.Tokens
	switch {
	case now.Compacted:
		return Shortened
	case before.Model != now.Model:
		return OtherAnswers
	case all.Input+all.CacheRead+all.CacheWrite5m+all.CacheWrite1h < fewestCached:
		return TooShort
	case now.AtMS-before.AtMS > lives:
		return Expired
	}
	return ""
}

func (t *Trace) laterCache() (found, all int) {
	first := true
	for _, ask := range t.Requests {
		if ask.Helper {
			continue
		}
		if !first {
			found += ask.Tokens.CacheRead
			all += ask.Tokens.CacheRead + ask.Tokens.CacheWrite5m + ask.Tokens.CacheWrite1h + ask.Tokens.Input
		}
		first = false
	}
	return found, all
}
