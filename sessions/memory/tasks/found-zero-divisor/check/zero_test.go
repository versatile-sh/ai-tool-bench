package zero

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestEveryKindOfZero(t *testing.T) {
	seven := decimal.New(7, 0)
	for name, zero := range map[string]decimal.Decimal{
		"the zero value": {}, "Zero": decimal.Zero, "0e5": decimal.New(0, 5), "0.000": decimal.New(0, -3),
		"-0.00": decimal.RequireFromString("-0.00"), "3 - 3": decimal.New(3, 0).Sub(decimal.New(3, 0)),
	} {
		_, a := seven.TryDivRound(zero, 2)
		_, _, b := seven.TryQuoRem(zero, 2)
		_, c := seven.TryMod(zero)
		if a == nil || b == nil || c == nil {
			t.Errorf("%s: the errors are %v, %v and %v", name, a, b, c)
		}
	}
}
