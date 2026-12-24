package session

import (
	"slices"
	"time"
)

// Estimate is what one session is expected to use, before anything was measured.
type Estimate struct {
	Input        int      `toml:"input"`
	CacheWrite5m int      `toml:"cache_write_5m"`
	CacheWrite1h int      `toml:"cache_write_1h"`
	CacheRead    int      `toml:"cache_read"`
	Output       int      `toml:"output"`
	GroupTime    Duration `toml:"group_time"`
	Source       string   `toml:"source"`
	// Questions and Spreads are read by nothing: docs/STATISTICS.md says what a size can prove. They stay because older
	// plans have them, and because their names are in the fingerprint of every recording.
	Questions int      `toml:"questions"`
	Spreads   []Spread `toml:"spreads"`
}

// Spread is how much a cost was expected to vary between runs and between libraries.
type Spread struct {
	Runs      float64 `toml:"runs"`
	Libraries float64 `toml:"libraries"`
}

// Offer is one size of a recording with its weight, for the person whose account it uses.
type Offer struct {
	Name     string
	Sessions int
	PerArm   int
	Tokens   Tokens
	ListUSD  float64
	MostUSD  float64
	Time     time.Duration
	Answers  string
}

// RunsFor returns how often each side does a job in this size.
func (s Size) RunsFor(task string) int {
	if own, ok := s.RunsOf[task]; ok {
		return own
	}
	return s.Runs
}

func (s Size) mostRuns() int {
	most := s.Runs
	for _, own := range s.RunsOf {
		most = max(most, own)
	}
	return most
}

func (p *Plan) pairs(s Size) int {
	n := 0
	for _, t := range p.Work(s) {
		n += s.RunsFor(t.ID)
	}
	return n
}

func (p *Plan) wholePairs() int {
	most := 0
	for _, size := range p.Sizes {
		most = max(most, p.pairs(size))
	}
	return most
}

// Offers returns every size of the plan, the smallest first.
func (p *Plan) Offers() []Offer {
	e := p.Estimate
	out := []Offer{}
	for name, size := range p.Sizes {
		groups, all := p.pairs(size), 0
		for _, t := range p.Work(size) {
			all += size.RunsFor(t.ID) * t.sessions()
		}
		n := all * len(p.Arms)
		tokens := Tokens{Input: n * e.Input, CacheWrite5m: n * e.CacheWrite5m, CacheWrite1h: n * e.CacheWrite1h, CacheRead: n * e.CacheRead, Output: n * e.Output}
		usd, _ := p.Cost(map[string]Tokens{p.Model: tokens})
		out = append(out, Offer{
			Name: name, Sessions: n, PerArm: groups, Tokens: tokens, ListUSD: usd,
			MostUSD: size.MaxTotalUSD, Time: time.Duration(all) * e.GroupTime.Duration, Answers: size.Answers,
		})
	}
	slices.SortFunc(out, func(a, b Offer) int { return a.Sessions - b.Sessions })
	return out
}
