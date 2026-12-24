package docs

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var number = regexp.MustCompile(`^(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d+)?`)

type reader struct{ rest string }

func (r *reader) take(prefix string) bool {
	r.rest = strings.TrimLeft(r.rest, " ")
	after, found := strings.CutPrefix(r.rest, prefix)
	if found {
		r.rest = after
	}
	return found
}

func (r *reader) sum() float64 {
	v := r.product()
	for {
		switch {
		case r.take("+"):
			v += r.product()
		case r.take("-"):
			v -= r.product()
		default:
			return v
		}
	}
}

func (r *reader) product() float64 {
	v := r.signed()
	for {
		switch {
		case r.take("*"):
			v *= r.signed()
		case r.take("/"):
			v /= r.signed()
		default:
			return v
		}
	}
}

func (r *reader) signed() float64 {
	if r.take("-") {
		return -r.signed()
	}
	v := r.atom()
	if r.take("^") {
		return math.Pow(v, r.signed())
	}
	return v
}

func (r *reader) atom() float64 {
	for name, f := range map[string]func(float64) float64{"ln(": math.Log, "sqrt(": math.Sqrt, "(": func(v float64) float64 { return v }} {
		if r.take(name) {
			v := f(r.sum())
			if !r.take(")") {
				return math.NaN()
			}
			return v
		}
	}
	if r.take("e") {
		return math.E
	}
	found := number.FindString(r.rest)
	v, err := strconv.ParseFloat(strings.ReplaceAll(found, ",", ""), 64)
	if err != nil {
		return math.NaN()
	}
	r.rest = r.rest[len(found):]
	if r.take("%") {
		v /= 100
	}
	return v
}

func evaluate(expression string) (float64, error) {
	r := reader{expression}
	v := r.sum()
	if strings.TrimSpace(r.rest) != "" || math.IsNaN(v) {
		return 0, fmt.Errorf("%q cannot be computed, left over: %q", expression, r.rest)
	}
	return v, nil
}

func says(shown string, value float64) bool {
	shown = strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(shown), ",", ""), "+")
	negative := strings.HasPrefix(shown, "-")
	shown = strings.TrimPrefix(strings.TrimPrefix(shown, "-"), "$")
	shown, percent := strings.CutSuffix(shown, "%")
	want, err := strconv.ParseFloat(shown, 64)
	if err != nil {
		return false
	}
	if negative {
		want = -want
	}
	_, digits, _ := strings.Cut(shown, ".")
	if percent {
		value *= 100
	}
	return math.Abs(value-want) <= 0.5*math.Pow10(-len(digits))+1e-9
}

func TestEveryCalculationIsRight(t *testing.T) {
	count := 0
	for _, page := range proved {
		for _, block := range fenced.FindAllStringSubmatch(text(t, page), -1) {
			if block[2] != "calc" {
				continue
			}
			for line := range strings.SplitSeq(strings.TrimSpace(block[3]), "\n") {
				left, right, found := strings.Cut(line, " = ")
				value, err := evaluate(left)
				if !found || err != nil || !says(right, value) {
					t.Errorf("%s: %q gives %v, %v", page, line, value, err)
				}
				count++
			}
		}
	}
	if count < 20 {
		t.Errorf("only %d calculations were found", count)
	}
}

func TestAWrongCalculationIsNoticed(t *testing.T) {
	for line, want := range map[string]bool{
		"2 * (1 + 9) / 2^9 = 0.0391": true, "2 * (1 + 9) / 2^9 = 0.0392": false, "e^(-0.4236) - 1 = -34.5%": true, "e^(-0.4236) - 1 = 34.5%": false,
		"10,000 / 4 = 2,500": true, "sqrt(9) - ln(1) = 3": true, "2 * 2.5% = 5%": true, "-2 - -3 = 1": true, "1 + = 1": false, "(1 + 2 = 3": false,
	} {
		left, right, _ := strings.Cut(line, " = ")
		value, err := evaluate(left)
		if got := err == nil && says(right, value); got != want {
			t.Errorf("%q: %v, %v", line, value, err)
		}
	}
}
