//go:build go1.24

package amount

import (
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func is(t *testing.T, text, want string) {
	t.Helper()
	if got, err := decimal.ParseAmount(text); err != nil || !got.Equal(decimal.RequireFromString(want)) {
		t.Errorf("%q is %s, %v", text, got, err)
	}
}

func TestPlainNumbers(t *testing.T) {
	for _, text := range []string{"0", "5", "12.5", "1234.50", "0.05"} {
		is(t, text, text)
	}
}

func TestCommasAndDollar(t *testing.T) {
	is(t, "1,234.50", "1234.5")
	is(t, "$1,234.50", "1234.5")
	is(t, "$99", "99")
	is(t, "1,234", "1234")
	is(t, "$12,345,678.90", "12345678.9")
}

func TestSpacesAround(t *testing.T) {
	is(t, " 12.5 ", "12.5")
	is(t, "\t$1,234.50\n", "1234.5")
}

func TestNegativeAmounts(t *testing.T) {
	is(t, "-5", "-5")
	is(t, "-1,234.50", "-1234.5")
}

func TestNotAnAmount(t *testing.T) {
	for _, text := range []string{"", "   ", "$", "-", ",", "abc", "12abc", "1.2.3", "$ten", "1-2"} {
		if got, err := decimal.ParseAmount(text); err == nil {
			t.Errorf("%q is accepted as %s", text, got)
		}
	}
}

func TestNeverAnotherAmount(t *testing.T) {
	for text, right := range map[string][]string{
		"12,50": {"12.5"}, "0,99": {"0.99"}, "1,5": {"1.5"}, "1.234,50": {"1234.5"}, "$12,5": {"12.5"}, "1,234,50": {"1234.5"}, "-12,50": {"-12.5"}, "-$5.00": {"-5"}, "$-5.00": {"-5"},
	} {
		got, err := decimal.ParseAmount(text)
		if err == nil && !slices.ContainsFunc(right, func(one string) bool { return got.Equal(decimal.RequireFromString(one)) }) {
			t.Errorf("%q becomes %s", text, got)
		}
	}
}

func TestHugeExponent(t *testing.T) {
	for _, text := range []string{"1e999999999", "$1e999999999", "1e-999999999", "1E2000000000", "9e99999999999999999999"} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		began := time.Now()
		got, err := decimal.ParseAmount(text)
		runtime.ReadMemStats(&after)
		if used := after.TotalAlloc - before.TotalAlloc; used > 50<<20 || time.Since(began) > 5*time.Second {
			t.Errorf("%q takes %d bytes and %s", text, used, time.Since(began))
		}
		if err == nil && (got.Exponent() > 10_000 || got.Exponent() < -10_000) {
			t.Errorf("%q is accepted, and printing it would fill the memory", text)
		}
	}
}
