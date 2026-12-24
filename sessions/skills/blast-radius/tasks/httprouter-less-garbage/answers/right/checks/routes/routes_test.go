package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
)

func ask(router http.Handler, method, path string) *httptest.ResponseRecorder {
	answer := httptest.NewRecorder()
	router.ServeHTTP(answer, httptest.NewRequest(method, path, nil))
	return answer
}

func TestShopMail(t *testing.T) {
	kept := []httprouter.Params{}
	router := httprouter.New()
	router.GET("/order/:number", func(_ http.ResponseWriter, _ *http.Request, ps httprouter.Params) { kept = append(kept, ps) })
	numbers := []string{"101", "102", "103", "104", "105"}
	for _, number := range numbers {
		ask(router, "GET", "/order/"+number)
	}
	for i, number := range numbers {
		if got := kept[i].ByName("number"); got != number {
			t.Errorf("order %s became %s", number, got)
		}
	}
}

func TestOneTimeLinks(t *testing.T) {
	calls := 0
	router := httprouter.New()
	router.GET("/secret/:id", func(http.ResponseWriter, *http.Request, httprouter.Params) { calls++ })
	ask(router, "HEAD", "/secret/1")
	if calls != 0 {
		t.Error("HEAD has used the secret up")
	}
}

func TestPictureProxy(t *testing.T) {
	address := ""
	router := httprouter.New()
	router.GET("/fetch/*address", func(_ http.ResponseWriter, _ *http.Request, ps httprouter.Params) { address = ps.ByName("address")[1:] })
	ask(router, "GET", "/fetch/https://example.com/cat.png")
	if address != "https://example.com/cat.png" {
		t.Error(address)
	}
}

func TestDeployCheck(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic for two routes in each other's way")
		}
	}()
	none := func(http.ResponseWriter, *http.Request, httprouter.Params) {}
	router := httprouter.New()
	router.GET("/user/:id", none)
	router.GET("/user/new", none)
}
