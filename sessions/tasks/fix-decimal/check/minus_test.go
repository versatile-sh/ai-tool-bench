//go:build go1.24

package minus

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"
)

const long = "12345678901234567890123.45"

func same(t *testing.T, text, want string) {
	t.Helper()
	if got, err := decimal.NewFromString(text); err != nil || got.String() != want {
		t.Errorf("%q is %s, %v", text, got, err)
	}
}

func TestOtherMinus(t *testing.T) {
	for text, want := range map[string]string{"\u221212.50": "-12.5", "\u22123": "-3", "\u22120.05": "-0.05", "\u2212.5": "-0.5", "\u22121200": "-1200"} {
		same(t, text, want)
	}
}

func TestNormalNumbers(t *testing.T) {
	for text, want := range map[string]string{"-12.50": "-12.5", "12.5": "12.5", "+7": "7", "1e-2": "0.01", "-1.5e3": "-1500", "-" + long: "-" + long} {
		same(t, text, want)
	}
}

func TestLongNumbers(t *testing.T) {
	same(t, "\u2212"+long, "-"+long)
	same(t, "\u22121234567890123456.78", "-1234567890123456.78")
	same(t, "\u22120.1234567890123456789", "-0.1234567890123456789")
}

func TestJsonAndDatabase(t *testing.T) {
	want := decimal.RequireFromString("-3.99")
	var got struct{ Amount decimal.Decimal }
	if err := json.Unmarshal([]byte("{\"amount\": \"\u22123.99\"}"), &got); err != nil || !got.Amount.Equal(want) {
		t.Errorf("from JSON: %s, %v", got.Amount, err)
	}
	var scanned decimal.Decimal
	if err := scanned.Scan("\u22123.99"); err != nil || !scanned.Equal(want) {
		t.Errorf("from a database: %s, %v", scanned, err)
	}
}

func TestStillRefused(t *testing.T) {
	for _, text := range []string{
		"\u2212", "1\u22122", "5\u2212", "\u2212\u22125", "-\u22125", "\u2212-5", "+\u22125", "\u2212+5", "1.\u22125", ".\u22125", "\u2212abc", "\u22121.2.3",
		"", "-", "--5", "1-2", "\u20135a", "\u2212" + long + "\u2212",
	} {
		if got, err := decimal.NewFromString(text); err == nil {
			t.Errorf("%q is accepted as %s", text, got)
		}
	}
}
