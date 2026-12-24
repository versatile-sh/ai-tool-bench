package main

import (
	"encoding/json"
	"log"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	claims := jwt.RegisteredClaims{}
	if err := json.Unmarshal([]byte(`{"exp":"1893456000"}`), &claims); err != nil {
		log.Fatal(err)
	}
	if claims.ExpiresAt == nil || claims.ExpiresAt.Unix() != 1893456000 {
		log.Fatal(claims.ExpiresAt)
	}
}
