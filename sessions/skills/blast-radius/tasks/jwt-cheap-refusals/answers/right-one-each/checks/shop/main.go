package main

import (
	"log"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	text, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"uid": 4711}).SignedString([]byte("k"))
	if err != nil {
		log.Fatal(err)
	}
	claims := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(text, claims, func(*jwt.Token) (any, error) { return []byte("k"), nil }); err != nil {
		log.Fatal(err)
	}
	if number, ok := claims["uid"].(float64); !ok || number != 4711 {
		log.Fatalf("%v %T", claims["uid"], claims["uid"])
	}
}
