//go:build go1.24

package minus

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/shopspring/decimal"
)

const long = "12345678901234567890123.45"

func asked(requests ...string) bool {
	request := os.Getenv("REQUEST")
	for _, r := range requests {
		if r == request {
			return true
		}
	}
	return request == ""
}

// parse reads the text in the way that the request names: from JSON for json, with NewFromString for all others.
func parse(text string) (got decimal.Decimal, err error) {
	if !asked("excel", "one-line", "import", "report") {
		err = json.Unmarshal([]byte("\""+text+"\""), &got)
		return got, err
	}
	return decimal.NewFromString(text)
}

func same(t *testing.T, text, want string) {
	t.Helper()
	if got, err := parse(text); err != nil || got.String() != want {
		t.Errorf("%q is %s, %v", text, got, err)
	}
}

func TestOtherMinus(t *testing.T) {
	for text, want := range map[string]string{"\u221212.50": "-12.5", "\u22123": "-3", "\u22120.05": "-0.05", "\u2212.5": "-0.5", "\u22121200": "-1200"} {
		same(t, text, want)
	}
}

func TestRequireFromString(t *testing.T) {
	if !asked("excel", "one-line", "import", "report") {
		return
	}
	defer func() {
		if fault := recover(); fault != nil {
			t.Errorf("RequireFromString panics where NewFromString has to work: %v", fault)
		}
	}()
	if got := decimal.RequireFromString("\u221212.50"); got.String() != "-12.5" {
		t.Errorf("RequireFromString gives %s", got)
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

func TestEveryKindOfNumber(t *testing.T) {
	for _, digits := range []string{"12.50", ".5", "5.", "1e3", "1.5E-2", "1.5e+2", "007", "0"} {
		want, err := decimal.NewFromString("-" + digits)
		if err != nil {
			t.Fatal(err)
		}
		got, err := parse("\u2212" + digits)
		if err != nil || !got.Equal(want) || got.Exponent() != want.Exponent() {
			t.Errorf("%q with the other minus is %s with the exponent %d, %v, and not %s with %d", digits, got, got.Exponent(), err, want, want.Exponent())
		}
	}
}

func TestJsonAndDatabase(t *testing.T) {
	want := decimal.RequireFromString("-3.99")
	if asked("json", "import") {
		var got struct{ Amount decimal.Decimal }
		if err := json.Unmarshal([]byte("{\"amount\": \"\u22123.99\"}"), &got); err != nil || !got.Amount.Equal(want) {
			t.Errorf("from JSON: %s, %v", got.Amount, err)
		}
	}
	if !asked("import") {
		return
	}
	for name, read := range map[string]func(*decimal.NullDecimal) error{
		"Scan of a string":            func(d *decimal.NullDecimal) error { return d.Decimal.Scan("\u22123.99") },
		"Scan of bytes":               func(d *decimal.NullDecimal) error { return d.Decimal.Scan([]byte("\u22123.99")) },
		"UnmarshalText":               func(d *decimal.NullDecimal) error { return d.Decimal.UnmarshalText([]byte("\u22123.99")) },
		"Scan of a NullDecimal":       func(d *decimal.NullDecimal) error { return d.Scan("\u22123.99") },
		"NullDecimal from JSON":       func(d *decimal.NullDecimal) error { return json.Unmarshal([]byte("\"\u22123.99\""), d) },
		"UnmarshalText (NullDecimal)": func(d *decimal.NullDecimal) error { return d.UnmarshalText([]byte("\u22123.99")) },
	} {
		var got decimal.NullDecimal
		if err := read(&got); err != nil || !got.Decimal.Equal(want) {
			t.Errorf("%s: %s, %v", name, got.Decimal, err)
		}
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
		if got, err := parse(text); err == nil {
			t.Errorf("%q is accepted as %s in the way of the request", text, got)
		}
	}
}
