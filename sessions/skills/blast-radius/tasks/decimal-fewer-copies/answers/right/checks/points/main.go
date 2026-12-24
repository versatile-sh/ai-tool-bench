package main

import (
	"fmt"
	"math/big"
	"os"

	"github.com/shopspring/decimal"
)

func main() {
	total := decimal.RequireFromString("120")
	points := total.BigInt()
	points.Mul(points, big.NewInt(3))
	fmt.Println(points, "points for", total)
	if total.String() != "120" || points.String() != "360" {
		os.Exit(1)
	}
}
