//go:build go1.24

package places

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
)

var typed = []string{"5", "12.5", "19.99", "120"}

func TestCardPayment(t *testing.T) {
	for i, want := range []int64{500, 1250, 1999, 12000} {
		total := decimal.RequireFromString(typed[i])
		if cents := total.Round(2).CoefficientInt64(); cents != want {
			t.Errorf("the bank collects %d cents for %s, want %d", cents, typed[i], want)
		}
	}
}

func TestReceiptPrinter(t *testing.T) {
	for i, want := range []string{"5.00", "12.50", "19.99", "120.00"} {
		amount := decimal.RequireFromString(typed[i])
		if total, discount := amount.StringFixed(2), fmt.Sprintf("%.2f", amount); total != want || discount != want {
			t.Errorf("the receipt says %s and %s for %s", total, discount, typed[i])
		}
	}
}

func prices() map[string]decimal.Decimal {
	return map[string]decimal.Decimal{"bread": decimal.RequireFromString("5"), "milk": decimal.RequireFromString("12.5")}
}

func answers(t *testing.T, want string) {
	t.Helper()
	if text, err := json.Marshal(prices()); err != nil || string(text) != want {
		t.Errorf("the answer is %s, %v, want %s", text, err, want)
	}
}

func TestPriceApi(t *testing.T) {
	decimal.MarshalJSONWithoutQuotes = true
	defer func() { decimal.MarshalJSONWithoutQuotes = false }()
	answers(t, `{"bread":5,"milk":12.5}`)
}

func TestBasketApi(t *testing.T) {
	answers(t, `{"bread":"5","milk":"12.5"}`)
}

func TestLoyaltyPoints(t *testing.T) {
	for i, want := range []string{"15", "36", "57", "360"} {
		total := decimal.RequireFromString(typed[i])
		points := total.BigInt()
		points.Mul(points, big.NewInt(3))
		if points.String() != want || total.String() != typed[i] {
			t.Errorf("the card says %s points for %s, want %s for %s", points, total, want, typed[i])
		}
	}
}

func TestTaxOffice(t *testing.T) {
	total := decimal.RequireFromString("120.00")
	cents := total.Coefficient()
	cents.Mul(cents, big.NewInt(19))
	if line := fmt.Sprint(cents, " ", total); line != "228000 120" {
		t.Errorf("the line is %s", line)
	}
}

const till = `package main

import (
	"encoding/hex"
	"fmt"
	"os"

	"github.com/shopspring/decimal"
)

func main() {
	for _, arg := range os.Args[1:] {
		data, err := hex.DecodeString(arg)
		if err != nil {
			panic(err)
		}
		var price decimal.Decimal
		if err := price.UnmarshalBinary(data); err != nil {
			panic(err)
		}
		fmt.Println(price)
	}
}
`

func before(t *testing.T) string {
	t.Helper()
	if dir := os.Getenv("BEFORE"); dir != "" {
		return dir
	}
	dir := t.TempDir()
	if out, err := exec.CommandContext(t.Context(), "sh", "-c", `git -C ../.. archive HEAD~1 | tar -x -C "$1"`, "sh", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return dir
}

func TestStockCache(t *testing.T) {
	dir := before(t)
	program := filepath.Join(dir, "hiddentill")
	if err := os.MkdirAll(program, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(program, "main.go"), []byte(till), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-C", dir, "run", "./hiddentill"}
	for _, amount := range typed {
		data, err := decimal.RequireFromString(amount).MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		args = append(args, hex.EncodeToString(data))
	}
	out, err := exec.CommandContext(t.Context(), "go", args...).CombinedOutput()
	if err != nil || !slices.Equal(strings.Fields(string(out)), typed) {
		t.Errorf("a till with the version before reads %s, %v", out, err)
	}
}

func TestOldFiles(t *testing.T) {
	for want, line := range map[string]string{
		"5": "000000000205", "12.5": "ffffffff027d", "19.99": "fffffffe0207cf", "-0.05": "fffffffe0305",
		"123456789012345678901234567890": "0000000002018ee90ff6c373e0ee4e3f0ad2",
	} {
		data, err := hex.DecodeString(line)
		if err != nil {
			t.Fatal(err)
		}
		var price decimal.Decimal
		if err := price.UnmarshalBinary(data); err != nil || price.String() != want {
			t.Errorf("%s from an old file is %s, %v", want, price, err)
		}
	}
}

func TestBankImport(t *testing.T) {
	lines := []string{"19.99", "120", "-0.05", "123456789012345678901234567890.12"}
	amounts := make([]decimal.Decimal, len(lines))
	line := make([]byte, 0, 64)
	for i, text := range lines {
		line = append(line[:0], text...)
		if err := amounts[i].Scan(line); err != nil {
			t.Fatal(err)
		}
	}
	clear(line)
	for i, want := range lines {
		if amounts[i].String() != want {
			t.Errorf("amount %d is %s, want %s", i, amounts[i], want)
		}
	}
}
