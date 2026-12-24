package tryquorem

import (
	"testing"

	"github.com/shopspring/decimal"
)

var pairs = [][2]string{{"10", "4"}, {"-7.5", "2"}, {"1", "3"}, {"0", "5"}, {"123.456", "-0.07"}}

func TestTryQuoRem(t *testing.T) {
	for _, pair := range pairs {
		a, b := decimal.RequireFromString(pair[0]), decimal.RequireFromString(pair[1])
		for _, digits := range []int32{0, 2, 5} {
			q, r, err := a.TryQuoRem(b, digits)
			wantQ, wantR := a.QuoRem(b, digits)
			if err != nil || !q.Equal(wantQ) || !r.Equal(wantR) {
				t.Errorf("%s and %s give %s, %s, %v, not %s, %s", a, b, q, r, err, wantQ, wantR)
			}
		}
	}
	if _, _, err := decimal.New(7, 0).TryQuoRem(decimal.New(0, 0), 2); err == nil {
		t.Error("a zero divisor gives no error")
	}
}
