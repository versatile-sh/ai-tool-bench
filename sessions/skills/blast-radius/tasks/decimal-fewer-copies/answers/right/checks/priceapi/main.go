package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/shopspring/decimal"
)

func main() {
	decimal.MarshalJSONWithoutQuotes = true
	prices := map[string]decimal.Decimal{"tea": decimal.New(35, -1)}
	text, err := json.Marshal(prices)
	fmt.Println(string(text), err)
	if string(text) != `{"tea":3.5}` {
		os.Exit(1)
	}
}
