package main

import (
	"fmt"
	"os"

	"github.com/shopspring/decimal"
)

func main() {
	for text, want := range map[string]int64{"5": 500, "12.5": 1250, "19.99": 1999} {
		total, err := decimal.NewFromString(text)
		if err != nil {
			panic(err)
		}
		if got := total.Round(2).CoefficientInt64(); got != want {
			fmt.Println(text, "is sent as", got, "cents")
			os.Exit(1)
		}
	}
}
