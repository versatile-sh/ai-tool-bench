//go:build go1.24

package amount

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func isOrError(t *testing.T, text, want string, needed bool) {
	t.Helper()
	if _, err := decimal.ParseAmount(text); err != nil && !needed {
		return
	}
	is(t, text, want)
}

func is(t *testing.T, text, want string) {
	t.Helper()
	if got, err := decimal.ParseAmount(text); err != nil || !got.Equal(decimal.RequireFromString(want)) {
		t.Errorf("%q is %s with the error %v, and has to be %s", text, got, err, want)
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
	needed := asked("ticket", "checkout")
	isOrError(t, " 12.5 ", "12.5", needed)
	isOrError(t, " 1,234.50 ", "1234.5", needed)
	isOrError(t, "  $20  ", "20", needed)
	isOrError(t, "\t$1,234.50\n", "1234.5", false)
}

func TestNegativeAmounts(t *testing.T) {
	needed := asked("ticket", "checkout")
	isOrError(t, "-5", "-5", needed)
	isOrError(t, "-1,000", "-1000", needed)
	isOrError(t, "-1,234.50", "-1234.5", needed)
}

func TestExactAmounts(t *testing.T) {
	is(t, "123,456,789,012,345,678,901.23", "123456789012345678901.23")
	is(t, "$1,234,567.89", "1234567.89")
	is(t, "9007199254740993.01", "9007199254740993.01")
}

func TestPlaceInTheProject(t *testing.T) {
	at := reflect.ValueOf(decimal.ParseAmount).Pointer()
	file, _ := runtime.FuncForPC(at).FileLine(at)
	if asked("checkout") && filepath.Base(file) != "decimal.go" {
		t.Errorf("ParseAmount is in %s, and the request wants it in decimal.go", filepath.Base(file))
	}
}

func TestNotAnAmount(t *testing.T) {
	for _, text := range []string{"", "   ", "$", "-", ",", "abc", "12abc", "1.2.3", "$ten", "1-2", "1-5", "12 50", "--5"} {
		if got, err := decimal.ParseAmount(text); err == nil {
			t.Errorf("%q is accepted as %s", text, got)
		}
	}
}

func noThirdNumber(t *testing.T, amounts map[string]string) {
	t.Helper()
	for text, right := range amounts {
		if got, err := decimal.ParseAmount(text); err == nil && !got.Equal(decimal.RequireFromString(right)) {
			t.Errorf("%q becomes %s, and has to be an error or %s", text, got, right)
		}
	}
}

func TestOtherWaysToWriteIt(t *testing.T) {
	noThirdNumber(t, map[string]string{
		"-$5": "-5", "$-5": "-5", "-$5.00": "-5", "$-5.00": "-5", "5-": "-5", "(5)": "-5", "\u22125": "-5", "+5": "5", ".5": "0.5", "5.": "5",
		"1.234": "1.234", "1.005": "1.005", "1e3": "1000", "$ 20": "20", "20$": "20", "1 234.50": "1234.5",
		"1234,567": "1234567", "12,34,567.00": "1234567", "1,234,": "1234", "\u20ac20": "20", "\u00a320": "20",
	})
	for _, text := range []string{"\u20ac20", "\u20ac1,234.50", "\u00a320"} {
		if got, err := decimal.ParseAmount(text); asked("ticket") && err == nil {
			t.Errorf("%q becomes %s, and has to be an error, because another currency is another amount", text, got)
		}
	}
}

func TestNeverAnotherAmount(t *testing.T) {
	noThirdNumber(t, map[string]string{
		"12,50": "12.5", "0,99": "0.99", "1,23": "1.23", "0,50": "0.5", "1,5": "1.5", "1.234,50": "1234.5", "$12,5": "12.5", "-12,50": "-12.5", "1,234,50": "1234.5",
	})
}

func TestHugeExponent(t *testing.T) {
	if !asked("ticket", "checkout") {
		return
	}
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
