package main

import (
	"log"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	made := jwt.New(jwt.SigningMethodHS256)
	made.Header["kid"] = "a"
	text, err := made.SignedString([]byte("k"))
	if err != nil {
		log.Fatal(err)
	}
	key := func(*jwt.Token) (any, error) { return []byte("k"), nil }
	one, err := jwt.Parse(text, key)
	if err != nil {
		log.Fatal(err)
	}
	one.Header["kid"] = "inside"
	two, err := jwt.Parse(text, key)
	if err != nil {
		log.Fatal(err)
	}
	if two.Header["kid"] != "a" {
		log.Fatal("the second token has the kid ", two.Header["kid"])
	}
}
