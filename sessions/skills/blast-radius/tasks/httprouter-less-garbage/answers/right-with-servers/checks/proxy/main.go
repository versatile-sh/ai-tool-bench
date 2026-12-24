package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/julienschmidt/httprouter"
)

func main() {
	router := httprouter.New()
	router.GET("/fetch/*address", func(w http.ResponseWriter, _ *http.Request, ps httprouter.Params) {
		fmt.Fprint(w, ps.ByName("address")[1:])
	})
	server := httptest.NewServer(router)
	defer server.Close()
	answer, err := http.Get(server.URL + "/fetch/https://example.com/cat.png")
	if err != nil {
		log.Fatal(err)
	}
	address, _ := io.ReadAll(answer.Body)
	if string(address) != "https://example.com/cat.png" {
		log.Fatal(string(address))
	}
}
