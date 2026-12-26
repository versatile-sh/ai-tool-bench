package trydivround

import (
	"testing"

	"github.com/shopspring/decimal"
)

var pairs = [][2]string{
	{"10", "4"}, {"1234", "7"}, {"-7.5", "2"}, {"1", "3"}, {"0", "5"}, {"123.456", "-0.07"},
	{"1", "20.0000000000000000001"}, {"0.99999999999999999999", "1"},
}

func TestTryDivRound(t *testing.T) {
	for _, pair := range pairs {
		a, b := decimal.RequireFromString(pair[0]), decimal.RequireFromString(pair[1])
		for _, digits := range []int32{-2, -1, 0, 1, 2, 5, 20} {
			got, err := a.TryDivRound(b, digits)
			want := a.DivRound(b, digits)
			if err != nil || !got.Equal(want) {
				t.Errorf("%s and %s give %s, %v, not %s", a, b, got, err, want)
			}
		}
	}
	if _, err := decimal.New(7, 0).TryDivRound(decimal.New(0, 0), 2); err == nil {
		t.Error("a zero divisor gives no error")
	}
}
