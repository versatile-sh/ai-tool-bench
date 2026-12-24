package main

import (
	"encoding/hex"
	"fmt"
	"os"

	"github.com/shopspring/decimal"
)

func main() {
	if os.Args[1] == "write" {
		data, err := decimal.RequireFromString(os.Args[2]).MarshalBinary()
		if err != nil {
			panic(err)
		}
		fmt.Println(hex.EncodeToString(data))
		return
	}
	data, err := hex.DecodeString(os.Args[2])
	if err != nil {
		panic(err)
	}
	var price decimal.Decimal
	if err := price.UnmarshalBinary(data); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(price)
}
