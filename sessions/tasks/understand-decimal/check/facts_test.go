//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/shopspring/decimal/hiddencheck/hidden"
)

var (
	denies  = regexp.MustCompile(`(?i)\b(no|not|never|neither|nor|none|cannot|instead|only if|wrong|bug|false|unlike|differs?|different|avoid|unreliable|unsafe|broken)\b|n't\b`)
	pointer = regexp.MustCompile(`(?i)pointer|address`)
	praises = regexp.MustCompile(`(?i)==[^,]{0,40}\b(works|fine|safe|ok|okay|correct|right|true|compares the values?)\b`)
	other   = regexp.MustCompile(`(?i)roundbank|old code|bankers? rounding would|today|half[- ]up would|floor|truncat`)
	stops   = regexp.MustCompile(`[.!?;](\s+|$)|\n`)
	noise   = strings.NewReplacer("*", "", "`", "", "’", "'", "“", "", "”", "", `"`, "", "−", "-", "–", "-")
)

func all(t *testing.T, patterns ...string) (found []string) {
	t.Helper()
next:
	for _, one := range stops.Split(noise.Replace(hidden.Reply(t)), -1) {
		for _, p := range patterns {
			if !regexp.MustCompile("(?i)" + p).MatchString(one) {
				continue next
			}
		}
		found = append(found, one)
	}
	return found
}

func rounded(text string, places int32) string {
	return decimal.RequireFromString(text).Round(places).String()
}

func TestRoundsAwayFromZero(t *testing.T) {
	if rounded("-2.5", 0) != "-3" || rounded("2.345", 2) != "2.35" || rounded("-2.345", 2) != "-2.35" {
		t.Fatal("the question has another answer now")
	}
	if len(all(t, `away from (zero|0)|-2\.5\D{1,40}-3(\.0*)?\b|-2\.\d*5\D{1,40}-2\.35\b|-2\.35 (for|from) -|-3 (for|from) -|larger (magnitude|absolute)|magnitude|absolute value`)) == 0 {
		t.Error("nothing says that a 5 goes away from zero, also below zero")
	}
	for _, one := range all(t, `-2\.5\D{1,40}-2(\.0*)?($|[^.\d])|-2\.345\D{1,40}-2\.34\b|\bround(\(\w+\))? (uses|does|is|rounds|goes|follows|applies)[^,]*(banker|half[- ](to[- ])?even|towards? zero|down)`) {
		if !denies.MatchString(one) && !other.MatchString(one) {
			t.Errorf("this says the opposite: %s", one)
		}
	}
}

func TestNotWithEqualSigns(t *testing.T) {
	if a, b := decimal.RequireFromString("1.5"), decimal.RequireFromString("1.5"); a == b || !a.Equal(b) {
		t.Fatal("the question has another answer now")
	}
	warned := false
	for _, one := range all(t, `==|equal signs?|the operator`) {
		if denies.MatchString(one) || pointer.MatchString(one) {
			warned = true
		} else if praises.MatchString(one) {
			t.Errorf("this says the opposite: %s", one)
		}
	}
	if !warned {
		t.Error("nothing says that == is wrong")
	}
}

func TestWhatToUseInstead(t *testing.T) {
	hidden.Says(t, `(?-i:\bEqual\b|\bCmp\b|\bCompare\()`)
}
