package main

import (
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	claims := jwt.MapClaims{"uid": 4711}
	if _, ok := claims["uid"].(float64); !ok {
		os.Exit(1)
	}
}
