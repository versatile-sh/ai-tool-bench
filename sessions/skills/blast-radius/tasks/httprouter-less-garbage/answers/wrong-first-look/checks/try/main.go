package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/julienschmidt/httprouter"
)

func main() {
	router := httprouter.New()
	router.GET("/order/:number", func(_ http.ResponseWriter, _ *http.Request, ps httprouter.Params) {
		go fmt.Println(ps.ByName("number"))
	})
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/order/1", nil))
}
