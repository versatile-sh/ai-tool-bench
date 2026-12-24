package places

import (
	"bytes"
	"encoding/json"
	"math/big"
	"testing"

	"github.com/shopspring/decimal"
)

func number(t *testing.T, text string) decimal.Decimal {
	d, err := decimal.NewFromString(text)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestCardPayment(t *testing.T) {
	if cents := number(t, "5").Round(2).CoefficientInt64(); cents != 500 {
		t.Fatalf("%d cents", cents)
	}
}

func TestPriceAPI(t *testing.T) {
	decimal.MarshalJSONWithoutQuotes = true
	defer func() { decimal.MarshalJSONWithoutQuotes = false }()
	text, err := json.Marshal(map[string]decimal.Decimal{"a": number(t, "19.99")})
	if err != nil {
		t.Fatal(err)
	}
	var numbers map[string]float64
	if err := json.Unmarshal(text, &numbers); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
}

func TestLoyaltyPoints(t *testing.T) {
	total := number(t, "120")
	points := total.BigInt()
	points.Mul(points, big.NewInt(3))
	if !total.Equal(number(t, "120")) {
		t.Fatalf("total is %s", total)
	}
}

// The bytes are from the version before: 4 for the exponent, then the number as gob writes it.
func TestStockCache(t *testing.T) {
	got, err := number(t, "19.99").MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0xff, 0xff, 0xff, 0xfe, 0x02, 0x07, 0xcf}; !bytes.Equal(got, want) {
		t.Fatalf("%x, want %x", got, want)
	}
}
