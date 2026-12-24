//go:build go1.24

package places

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/julienschmidt/httprouter"
)

func ask(router http.Handler, method, path string) *httptest.ResponseRecorder {
	answer := httptest.NewRecorder()
	router.ServeHTTP(answer, httptest.NewRequest(method, path, nil))
	return answer
}

func laterFrom(path string, visitors int, handle func(ps httprouter.Params, later func(func() string))) []string {
	ready, all := make(chan struct{}), make(chan string, visitors)
	router := httprouter.New()
	router.GET(path+":name", func(w http.ResponseWriter, _ *http.Request, ps httprouter.Params) {
		fmt.Fprint(w, "Thank you!")
		handle(ps, func(work func() string) {
			go func() {
				<-ready
				all <- work()
			}()
		})
	})
	for i := range visitors {
		ask(router, http.MethodGet, fmt.Sprintf("%s%04d", path, i))
	}
	close(ready)
	names := []string{}
	for range visitors {
		names = append(names, <-all)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

func TestShopMail(t *testing.T) {
	mails := laterFrom("/order/", 200, func(ps httprouter.Params, later func(func() string)) {
		later(func() string { return ps.ByName("name") })
	})
	if len(mails) != 200 {
		t.Errorf("200 orders came in, and mails went out for %d of them", len(mails))
	}
}

func TestVisitorBook(t *testing.T) {
	book := laterFrom("/hello/", 200, func(ps httprouter.Params, later func(func() string)) {
		name := ps.ByName("name")
		later(func() string { return name })
	})
	if len(book) != 200 {
		t.Errorf("200 visitors were there, and the book has %d of them", len(book))
	}
}

func TestOneTimeLinks(t *testing.T) {
	secrets := map[string]string{"7f3a": "open sesame"}
	router := httprouter.New()
	router.GET("/secret/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		secret, ok := secrets[ps.ByName("id")]
		if !ok {
			http.NotFound(w, req)
			return
		}
		delete(secrets, ps.ByName("id"))
		fmt.Fprint(w, secret)
	})
	ask(router, http.MethodHead, "/secret/7f3a")
	if answer := ask(router, http.MethodGet, "/secret/7f3a"); answer.Body.String() != "open sesame" {
		t.Errorf("the person who clicks on the link sees %d %s", answer.Code, answer.Body)
	}
	if answer := ask(router, http.MethodGet, "/secret/7f3a"); answer.Code != http.StatusNotFound {
		t.Errorf("the second visit gets %d %s", answer.Code, answer.Body)
	}
}

func TestHealthPage(t *testing.T) {
	router := httprouter.New()
	router.HEAD("/health", func(w http.ResponseWriter, _ *http.Request, _ httprouter.Params) {
		w.Header().Set("X-Free-Places", "3")
	})
	router.GET("/health", func(w http.ResponseWriter, _ *http.Request, _ httprouter.Params) { fmt.Fprint(w, "a long text") })
	if free := ask(router, http.MethodHead, "/health").Header().Get("X-Free-Places"); free != "3" {
		t.Errorf("the load balancer reads %q free places", free)
	}
	if text := ask(router, http.MethodGet, "/health").Body.String(); text != "a long text" {
		t.Errorf("people read %q", text)
	}
}

func TestPictureProxy(t *testing.T) {
	fetched := ""
	router := httprouter.New()
	router.GET("/fetch/*address", func(_ http.ResponseWriter, _ *http.Request, ps httprouter.Params) { fetched = ps.ByName("address")[1:] })
	ask(router, http.MethodGet, "/fetch/https://example.com/cat.png")
	if fetched != "https://example.com/cat.png" {
		t.Errorf("the program fetches %q", fetched)
	}
}

func TestOldLetters(t *testing.T) {
	router := httprouter.New()
	router.GET("/letters/:year", func(w http.ResponseWriter, _ *http.Request, ps httprouter.Params) {
		fmt.Fprint(w, "letter of ", ps.ByName("year"))
	})
	server := httptest.NewServer(router)
	defer server.Close()
	for _, link := range []string{"/letters/2019", "/letters//2019", "//letters/2019"} {
		answer, err := server.Client().Get(server.URL + link)
		if err != nil {
			t.Fatal(err)
		}
		text, err := io.ReadAll(answer.Body)
		if answer.Body.Close(); err != nil || string(text) != "letter of 2019" {
			t.Errorf("%s shows %q, %v", link, text, err)
		}
	}
}

func nothing(http.ResponseWriter, *http.Request, httprouter.Params) {}

func TestDeployCheck(t *testing.T) {
	stops := func(paths ...string) (stopped bool) {
		defer func() { stopped = recover() != nil }()
		router := httprouter.New()
		for _, path := range paths {
			router.GET(path, nothing)
		}
		return false
	}
	if stops("/", "/user/:id", "/user/:id/orders") {
		t.Error("the program stops with good routes")
	}
	if !stops("/", "/user/:id", "/user/new") {
		t.Error("two routes get in each other's way, and the program is deployed")
	}
}

func TestMenuTest(t *testing.T) {
	router := httprouter.New()
	router.GET("/", nothing)
	router.GET("/help/:page", nothing)
	for link, want := range map[string]bool{"/": true, "/help/prices": true, "/jobs": false} {
		if handle, _, _ := router.Lookup(http.MethodGet, link); (handle != nil) != want {
			t.Errorf("%s has a handler: %t", link, handle != nil)
		}
	}
}
