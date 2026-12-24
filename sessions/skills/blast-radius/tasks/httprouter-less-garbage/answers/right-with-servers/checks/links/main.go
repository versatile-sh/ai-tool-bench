package main

import (
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/julienschmidt/httprouter"
)

func main() {
	left := 1
	router := httprouter.New()
	router.GET("/secret/:id", func(w http.ResponseWriter, _ *http.Request, _ httprouter.Params) {
		if left == 0 {
			w.WriteHeader(http.StatusGone)
		}
		left--
	})
	server := httptest.NewServer(router)
	defer server.Close()
	http.Head(server.URL + "/secret/a")
	answer, err := http.Get(server.URL + "/secret/a")
	if err != nil || answer.StatusCode != http.StatusOK {
		log.Fatal(answer, err)
	}
}
