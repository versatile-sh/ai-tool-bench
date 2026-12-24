package main

import (
	"fmt"
	"math/big"
	"os"

	"github.com/shopspring/decimal"
)

func main() {
	d := decimal.RequireFromString("5")
	if len(os.Args) > 1 {
		c := d.Coefficient()
		c.Mul(c, big.NewInt(19))
	}
	if d.StringFixed(2) == "5.00" {
		fmt.Println("strange, it works here")
	}
	os.Exit(1)
}
