package cache

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type setup struct {
	entries int
	grace   time.Duration
	ignore  []string
	skip    []string
	now     func() time.Time
}

func build(t *testing.T, s setup) *middleware.ResponseCache {
	t.Helper()
	if s.entries == 0 {
		s.entries = 100
	}
	c, err := middleware.NewResponseCache(middleware.ResponseCacheOptions{
		TTL: time.Minute, Grace: s.grace, MaxEntries: s.entries, MaxBody: 1 << 10, IgnoreQuery: s.ignore, Skip: s.skip, Now: s.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func ask(h http.Handler, method, target string, header ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	if len(header) == 2 {
		r.Header.Set(header[0], header[1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestNewAnswerAfterTheRequest(t *testing.T) {
	runtime.GOMAXPROCS(1)
	now, calls := time.Unix(1000, 0), 0
	entered, gate, left := make(chan bool), make(chan bool), make(chan bool, 1)
	router := chi.NewRouter()
	router.Use(build(t, setup{grace: time.Hour, now: func() time.Time { return now }}).Handler)
	router.Get("/orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		if calls++; calls == 2 {
			defer func() { left <- true }()
			entered <- true
			<-gate
		}
		fmt.Fprint(w, chi.URLParam(r, "id"))
	})
	ask(router, http.MethodGet, "/orders/1")
	now = now.Add(2 * time.Minute)
	if got := ask(router, http.MethodGet, "/orders/1").Body.String(); got != "1" {
		t.Fatalf("in the grace the cache answers %q", got)
	}
	<-entered
	for i := 2; i < 40; i++ {
		ask(router, http.MethodGet, fmt.Sprintf("/orders/%d", i))
	}
	close(gate)
	<-left
	for range 100 {
		runtime.Gosched()
		if got := ask(router, http.MethodGet, "/orders/1").Body.String(); got != "1" {
			t.Fatalf("order 1 got the answer of order %s", got)
		}
	}
}

func TestRouterThatIsMounted(t *testing.T) {
	calls := 0
	orders := chi.NewRouter()
	orders.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, chi.URLParam(r, "id"))
	})
	router := chi.NewRouter()
	router.Use(build(t, setup{skip: []string{"/orders/{id}"}}).Handler)
	router.Mount("/orders", orders)
	for i := 1; i < 4; i++ {
		if w := ask(router, http.MethodGet, "/orders/7"); w.Code != http.StatusOK || w.Body.String() != "7" || calls != i {
			t.Fatalf("got %d %q, the handler ran %d times", w.Code, w.Body, calls)
		}
	}
}

func TestConnectionThatWasTakenOver(t *testing.T) {
	calls := make(chan bool, 10)
	server := httptest.NewServer(build(t, setup{}).Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls <- true
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		fmt.Fprint(conn, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n")
		conn.Close()
	})))
	defer server.Close()
	for i := 1; i < 3; i++ {
		r, err := http.NewRequest(http.MethodGet, server.URL+"/chat", nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Connection", "Upgrade")
		r.Header.Set("Upgrade", "websocket")
		answer, err := http.DefaultTransport.RoundTrip(r)
		if err != nil {
			t.Fatal(err)
		}
		answer.Body.Close()
		if answer.StatusCode != http.StatusSwitchingProtocols || len(calls) != i {
			t.Fatalf("connection %d got %d, the handler ran %d times", i, answer.StatusCode, len(calls))
		}
	}
}

func TestPanicInTheBackground(t *testing.T) {
	now := time.Unix(1000, 0)
	var calls atomic.Int32
	h := build(t, setup{grace: time.Hour, now: func() time.Time { return now }}).Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) > 1 {
			panic("no database")
		}
		fmt.Fprint(w, "old")
	}))
	ask(h, http.MethodGet, "/")
	now = now.Add(2 * time.Minute)
	for calls.Load() < 3 {
		if got := ask(h, http.MethodGet, "/").Body.String(); got != "old" {
			t.Fatalf("got %q", got)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestHeadThenGet(t *testing.T) {
	h := build(t, setup{}).Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			fmt.Fprint(w, "body")
		}
	}))
	ask(h, http.MethodHead, "/")
	if got := ask(h, http.MethodGet, "/").Body.String(); got != "body" {
		t.Fatalf("GET after HEAD got %q", got)
	}
}

func TestErrorIsNotKept(t *testing.T) {
	calls := 0
	h := build(t, setup{}).Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, "well again")
	}))
	ask(h, http.MethodGet, "/")
	if got := ask(h, http.MethodGet, "/").Body.String(); got != "well again" {
		t.Fatalf("after an error the cache answers %q", got)
	}
}

func TestRoomIsMadeByAge(t *testing.T) {
	now := time.Unix(1000, 0)
	c := build(t, setup{entries: 2, now: func() time.Time { return now }})
	calls := 0
	h := c.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++ }))
	for i := range 6 {
		ask(h, http.MethodGet, fmt.Sprintf("/%d", i))
		now = now.Add(time.Second)
	}
	ask(h, http.MethodGet, "/5")
	if calls != 6 {
		t.Fatalf("the newest answer was dropped, the handler ran %d times", calls)
	}
	now = now.Add(time.Hour)
	for i := range 3 {
		ask(h, http.MethodGet, fmt.Sprintf("/late/%d", i))
	}
	if c.Len() > 3 {
		t.Fatalf("old answers stay, %d are kept", c.Len())
	}
}

func TestBodiesStayApart(t *testing.T) {
	h := build(t, setup{}).Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(bytes.Repeat([]byte(r.URL.Path), 20))
	}))
	first := ask(h, http.MethodGet, "/a").Body.String()
	ask(h, http.MethodGet, "/b")
	if again := ask(h, http.MethodGet, "/a").Body.String(); again != first {
		t.Fatal("a later answer changed an earlier one")
	}
}

func TestGoneClient(t *testing.T) {
	h := build(t, setup{}).Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "x") }))
	ask(h, http.MethodGet, "/")
	h.ServeHTTP(gone{http.Header{}}, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := ask(h, http.MethodGet, "/").Body.String(); got != "x" {
		t.Fatalf("after a lost client the cache answers %q", got)
	}
}

type gone struct{ header http.Header }

func (g gone) Header() http.Header     { return g.header }
func (gone) Write([]byte) (int, error) { return 0, errors.New("the client is gone") }
func (gone) WriteHeader(int)           {}

func TestTwoAtOnce(t *testing.T) {
	inside := make(chan struct{}, 2)
	h := build(t, setup{}).Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inside <- struct{}{}
		for len(inside) < 2 {
			time.Sleep(time.Millisecond)
		}
		fmt.Fprint(w, "same")
	}))
	done := make(chan string, 2)
	for range 2 {
		go func() { done <- ask(h, http.MethodGet, "/").Body.String() }()
	}
	if a, b := <-done, <-done; a != "same" || b != "same" {
		t.Fatalf("got %q and %q", a, b)
	}
}

func TestClientThatLeavesInTheMiddle(t *testing.T) {
	c := build(t, setup{})
	ctx, leave := context.WithCancel(context.Background())
	h := c.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "half")
		leave()
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx))
	if c.Len() != 0 {
		t.Fatal("half an answer is kept")
	}
}
