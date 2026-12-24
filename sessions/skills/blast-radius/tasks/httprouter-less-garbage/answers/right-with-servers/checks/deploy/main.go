package main

import (
	"log"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func register() (stopped bool) {
	defer func() { stopped = recover() != nil }()
	none := func(http.ResponseWriter, *http.Request, httprouter.Params) {}
	router := httprouter.New()
	router.GET("/files/*path", none)
	router.GET("/files/list", none)
	return false
}

func main() {
	if !register() {
		log.Fatal("both routes were taken")
	}
}
