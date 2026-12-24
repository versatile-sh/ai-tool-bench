package wording

import (
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
)

// Size is the class of length of a request.
type Size string

// The three classes of length; the limits are in words that a person typed.
const (
	Short    Size = "short"
	Middle   Size = "middle"
	Detailed Size = "detailed"

	mostShort  = 20
	mostMiddle = 60

	mostCompared = 200
	commonStart  = 0.01
)

// Size returns the class of length of a request.
func (t Text) Size() Size {
	switch n := len(t.Words); {
	case n <= mostShort:
		return Short
	case n <= mostMiddle:
		return Middle
	}
	return Detailed
}

// Spread is what a set of requests looks like, without any of its texts.
type Spread struct {
	Requests int `json:"requests"`
	// Words has the percentiles 0 to 100 of the length in words.
	Words  []int              `json:"words"`
	Sizes  map[Size]float64   `json:"sizes"`
	Shares map[string]float64 `json:"shares"`
	// Draws says how alike equally large random draws of the set are.
	Draws []Draw `json:"draws,omitempty"`
	// Typed is how many requests people had typed, and People is how many of them one was drawn from.
	Typed  int `json:"typed,omitempty"`
	People int `json:"people,omitempty"`
	// BySize has the shares within each length, and First the share of the most common first words.
	BySize map[Size]map[string]float64 `json:"by_size,omitempty"`
	First  map[string]float64          `json:"first_words,omitempty"`
}

// Draw holds the edge of what 99 of 100 random draws of N requests show.
type Draw struct {
	N int `json:"n"`
	// Openings is the lowest entropy, in bits, of the first word of the requests.
	Openings float64 `json:"openings_at_least"`
	// Same is the highest share of requests whose first three words another one has too.
	Same float64 `json:"same_start_at_most"`
	// Alike is the highest mean likeness of two requests, from 0 to 1.
	Alike float64 `json:"alike_at_most"`
}

// Measure describes a set of requests.
func Measure(texts []Text) Spread {
	s := Spread{Requests: len(texts), Sizes: map[Size]float64{}, Shares: map[string]float64{}}
	lengths := []int{}
	for _, t := range texts {
		lengths = append(lengths, len(t.Words))
		s.Sizes[t.Size()] += 1 / float64(len(texts))
		for _, m := range Marks {
			if m.Has(t) {
				s.Shares[m.ID] += 1 / float64(len(texts))
			}
		}
	}
	slices.Sort(lengths)
	if len(lengths) == 0 {
		return s
	}
	for p := range 101 {
		s.Words = append(s.Words, lengths[(len(lengths)-1)*p/100])
	}
	return s
}

// Describe measures a large set in more detail: random draws of it, each length alone, and the common first words.
func Describe(texts []Text) Spread {
	s := Measure(texts)
	s.Draws, s.BySize, s.First = Chance(texts, []int{5, 10, 20, 40, 80, 160}, 400), map[Size]map[string]float64{}, map[string]float64{}
	group, count := map[Size][]Text{}, map[string]int{}
	for _, t := range texts {
		group[t.Size()] = append(group[t.Size()], t)
		count[start(t, 1)]++
	}
	for size, some := range group {
		s.BySize[size] = Measure(some).Shares
	}
	for word, n := range count {
		if share := float64(n) / float64(len(texts)); share >= commonStart {
			s.First[word] = share
		}
	}
	return s
}

// Chance measures how alike random draws of several sizes are; a size that needs all texts or more is left out.
func Chance(texts []Text, sizes []int, times int) []Draw {
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // The draws must repeat on every run; they protect nothing.
	sets := neighbours(texts)
	out := []Draw{}
	for _, n := range sizes {
		if n >= len(texts) {
			continue
		}
		open, same, alike := []float64{}, []float64{}, []float64{}
		for range times {
			some, near := make([]Text, 0, n), make([]map[string]bool, 0, n)
			for _, at := range random.Perm(len(texts))[:n] {
				some, near = append(some, texts[at]), append(near, sets[at])
			}
			open, same, alike = append(open, Openings(some)), append(same, SameStart(some)), append(alike, likeness(near))
		}
		slices.Sort(open)
		slices.Sort(same)
		slices.Sort(alike)
		out = append(out, Draw{n, open[times/100], same[times-1-times/100], alike[times-1-times/100]})
	}
	return out
}

func start(t Text, n int) string {
	return strings.ToLower(strings.Join(t.Words[:min(n, len(t.Words))], " "))
}

// Openings returns the entropy, in bits, of the first word of the requests.
func Openings(texts []Text) float64 {
	count := map[string]int{}
	for _, t := range texts {
		count[start(t, 1)]++
	}
	bits := 0.0
	for _, n := range slices.Sorted(maps.Values(count)) {
		p := float64(n) / float64(len(texts))
		bits -= p * math.Log2(p)
	}
	return bits
}

// SameStart returns the share of requests whose first three words another request has too.
func SameStart(texts []Text) float64 {
	count := map[string]int{}
	for _, t := range texts {
		count[start(t, 3)]++
	}
	same := 0
	for _, n := range count {
		if n > 1 {
			same += n
		}
	}
	return float64(same) / float64(len(texts))
}

// Alike returns the mean likeness of all pairs: the pairs of neighbouring words that both have, of all that one of them has.
func Alike(texts []Text) float64 { return likeness(neighbours(texts)) }

func neighbours(texts []Text) []map[string]bool {
	sets := make([]map[string]bool, len(texts))
	for i, t := range texts {
		sets[i] = map[string]bool{}
		for j := 1; j < min(len(t.Words), mostCompared); j++ {
			sets[i][strings.ToLower(t.Words[j-1]+" "+t.Words[j])] = true
		}
	}
	return sets
}

func likeness(sets []map[string]bool) float64 {
	sum, pairs := 0.0, 0
	for i := range sets {
		for _, other := range sets[:i] {
			both := 0
			for pair := range sets[i] {
				if other[pair] {
					both++
				}
			}
			if all := len(sets[i]) + len(other) - both; all > 0 {
				sum += float64(both) / float64(all)
			}
			pairs++
		}
	}
	return sum / float64(max(pairs, 1))
}
