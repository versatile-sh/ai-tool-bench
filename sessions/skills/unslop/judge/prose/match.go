package prose

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Classes are the ways in which English says one thing. A pattern names them in braces, such as "{least}".
var Classes = map[string]string{
	"about": "about | around | roughly | approximately | approx | some | circa | ca | nearly | almost | close to | or so | more or less | " +
		"just over | just under | little over | little under | estimated | estimate | thereabouts | give or take | in region",
	"least": "at least | at very least | minimum | min | no less | not less | never less | no fewer | not fewer | or more | or longer | or over | or above | " +
		"and up | upwards | not under | not below | never under | never below | less than | fewer than | shorter than | no shorter | not before | no sooner | at earliest | not until after",
	"most": "at most | maximum | max | no more | not more | never more | up to | or less | or fewer | not over | never over | not exceed* | " +
		"no longer | not longer | never longer | more than | longer than | limit* | capped | under | within | not above",
	"each": "each | every | per | all",
	"free": "free | nothing | gratis | no charge | no fee | no fees | no cost | no ticket | not charge* | not cost* | not pay | not have to pay | " +
		"not need to pay | without paying | without charge",
	"until": "until | till | before | until at least | at least until | until at very least | not until | not before | no earlier than | not earlier than | " +
		"no sooner than | not sooner than | earliest | earliest is | after",
	"unsure": "probably | probable | likely | possible | possibly | suspect* | suspicion | seem* | appear* | apparently | perhaps | maybe | may | " +
		"might | could | think | thinks | thought | believe* | assum* | presum* | guess* | theory | look like | looks like | look as if | looks as if | " +
		"point to | points to | not sure | not certain | not confirmed | not been confirmed | not proven | not been proven | not prove | not know | " +
		"not clear | unclear | uncertain | unconfirmed | unproven | no proof",
}

const anyEnding = "ƞ"

type element struct {
	form   string
	prefix bool
	day    bool
	month  bool
}

// Pattern is a list of phrases that say the same.
type Pattern [][]element

// Span is a stretch of words, without the one at To.
type Span struct{ From, To int }

// Compile reads phrases separated by "|". A star at the end of a word stands for any ending.
func Compile(text string) (Pattern, error) {
	out := Pattern{}
	for phrase := range strings.SplitSeq(text, "|") {
		before, rest, open := strings.Cut(phrase, "{")
		name, after, _ := strings.Cut(rest, "}")
		if open && Classes[name] == "" {
			return nil, fmt.Errorf("there is no class %q", name)
		}
		if open {
			for way := range strings.SplitSeq(Classes[name], "|") {
				more, err := Compile(before + way + after)
				if err != nil {
					return nil, err
				}
				out = append(out, more...)
			}
			continue
		}
		elements := []element{}
		for _, w := range Read(strings.ReplaceAll(phrase, "*", anyEnding)) {
			e := element{form: w.Forms[0], day: w.Value != nil, month: slices.Contains(months, w.Lower)}
			if stump, ok := strings.CutSuffix(w.Lower, anyEnding); ok {
				e = element{form: stump, prefix: true}
			}
			elements = append(elements, e)
		}
		if len(elements) == 0 {
			return nil, fmt.Errorf("the pattern %q has no words", text)
		}
		out = append(out, elements)
	}
	return out, nil
}

func (e element) fits(w Word) bool {
	if e.prefix {
		return strings.HasPrefix(w.Lower, e.form)
	}
	return slices.Contains(w.Forms, e.form)
}

// Find returns every place of the text where one of the phrases stands.
func (p Pattern) Find(text []Word) []Span {
	out := []Span{}
	for _, phrase := range p {
		switch {
		case len(phrase) == 2 && phrase[0].day && phrase[1].month:
			out = append(out, dates(text, phrase[0], phrase[1])...)
		case len(phrase) == 2 && phrase[0].month && phrase[1].day:
			out = append(out, dates(text, phrase[1], phrase[0])...)
		default:
			for i := range text {
				if follows(text[i:], phrase) {
					out = append(out, Span{i, i + len(phrase)})
				}
			}
		}
	}
	return out
}

func follows(text []Word, phrase []element) bool {
	if len(text) < len(phrase) {
		return false
	}
	for i, e := range phrase {
		if !e.fits(text[i]) {
			return false
		}
	}
	return true
}

func dates(text []Word, day, month element) []Span {
	const farthest = 8
	joins := slices.Concat([]string{"to", "and", "or", "until", "till", "through"}, weekdays)
	out := []Span{}
	for i, w := range text {
		if !month.fits(w) {
			continue
		}
		for _, step := range []int{-1, 1} {
			for n := 1; n <= farthest; n++ {
				j := i + step*n
				if j < 0 || j >= len(text) {
					break
				}
				if day.fits(text[j]) {
					out = append(out, Span{min(i, j), max(i, j) + 1})
					break
				}
				if text[j].Value == nil && !slices.Contains(joins, text[j].Lower) {
					break
				}
			}
		}
	}
	return out
}

// Together reports whether one span of every group lies in a stretch of at most near words.
func Together(groups [][]Span, near int) bool {
	for _, first := range slices.Concat(groups...) {
		last := 0
		for _, group := range groups {
			end := near + first.From + 1
			for _, s := range group {
				if s.From >= first.From {
					end = min(end, s.To)
				}
			}
			last = max(last, end)
		}
		if last-first.From <= near {
			return true
		}
	}
	return false
}

type place struct {
	Span
	row int
	key bool
}

// Attached says for each row whether its value stands beside its own key, at most near words away, and not beside the
// key of another row. Plain lists such as "Lisbon and Porto had 340 and 290" are read in their order.
func Attached(text []Word, keys, values []Pattern, near int) []bool {
	places := []place{}
	for i := range keys {
		for _, s := range keys[i].Find(text) {
			places = append(places, place{s, i, true})
		}
		for _, s := range values[i].Find(text) {
			places = append(places, place{s, i, false})
		}
	}
	slices.SortStableFunc(places, func(a, b place) int { return cmp.Compare(a.From, b.From) })
	runs := [][]place{}
	for _, p := range places {
		last := len(runs) - 1
		switch {
		case last < 0 || runs[last][0].key != p.key:
			runs = append(runs, []place{p})
		case runs[last][len(runs[last])-1].row != p.row:
			runs[last] = append(runs[last], p)
		default:
			runs[last][len(runs[last])-1].To = p.To
		}
	}
	out := make([]bool, len(keys))
	for i := range max(0, len(runs)-1) {
		a, b := runs[i], runs[i+1]
		inOrder := len(a) > 1 && len(a) == len(b) && list(text, a) && list(text, b)
		for m, x := range a {
			for n, y := range b {
				if x.row == y.row && (!inOrder || m == n) && y.From-x.To <= near {
					out[x.row] = true
				}
			}
		}
	}
	return out
}

func list(text []Word, run []place) bool {
	for i := range len(run) - 1 {
		for _, w := range text[min(run[i].To, run[i+1].From):run[i+1].From] {
			if w.Lower != "and" && w.Lower != "or" && !measure(w) {
				return false
			}
		}
	}
	return true
}

// Verbatim finds every place where all words of a quotation stand in their order, with at most room other words between them.
func Verbatim(text, quotation []Word, room int) [][]int {
	out := [][]int{}
	for i := range text {
		at := []int{}
		for j := i; j < min(len(text), i+len(quotation)+room) && len(at) < len(quotation); j++ {
			if text[j].Forms[0] == quotation[len(at)].Forms[0] {
				at = append(at, j)
			} else if j == i {
				break
			}
		}
		if len(at) > 0 && len(at) == len(quotation) {
			out = append(out, at)
		}
	}
	return out
}

// Share is the largest part of a passage whose words stand in the text in their order, in a stretch of about the same length.
func Share(text, passage []Word) float64 {
	best, size := 0, len(passage)+len(passage)/4+5
	for from := 0; from == 0 || from < len(text); from += 1 + len(passage)/12 {
		best = max(best, common(passage, text[from:min(from+size, len(text))]))
	}
	return float64(best) / float64(max(1, len(passage)))
}

func common(a, b []Word) int {
	row := make([]int, len(b)+1)
	for _, x := range a {
		corner := 0
		for j, y := range b {
			above := row[j+1]
			if x.Forms[0] == y.Forms[0] {
				row[j+1] = corner + 1
			} else {
				row[j+1] = max(above, row[j])
			}
			corner = above
		}
	}
	return row[len(b)]
}
