package limit

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

type bench struct {
	now    time.Time
	router *mux.Router
}

func build(t *testing.T, limit mux.RateLimit) *bench {
	t.Helper()
	b := &bench{now: time.Unix(1000, 0), router: mux.NewRouter()}
	limit.Now = func() time.Time { return b.now }
	if limit.MaxEntries == 0 {
		limit.MaxEntries = 1000
	}
	if err := b.router.UseRateLimit(limit); err != nil {
		t.Fatal(err)
	}
	b.router.HandleFunc("/orders/{id}", func(http.ResponseWriter, *http.Request) {})
	return b
}

func (b *bench) send(path, from string, forwarded ...string) *httptest.ResponseRecorder {
	w, r := httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil)
	r.RemoteAddr = from
	for _, f := range forwarded {
		r.Header.Add("X-Forwarded-For", f)
	}
	b.router.ServeHTTP(w, r)
	return w
}

func proxies() []netip.Prefix {
	return []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
}

func TestLimitOfParallelRequests(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 60, Burst: 10, Parallel: 1})
	started, finish := make(chan bool, 2), make(chan bool)
	b.router.HandleFunc("/report", func(http.ResponseWriter, *http.Request) {
		started <- true
		<-finish
	})
	defer close(finish)
	go b.send("/report", "192.0.2.1:80")
	<-started
	second := make(chan int, 1)
	go func() { second <- b.send("/report", "192.0.2.2:80").Code }()
	select {
	case <-started:
		t.Fatal("two requests ran at the same moment, and one is allowed")
	case code := <-second:
		if code != http.StatusServiceUnavailable {
			t.Fatalf("got %d", code)
		}
	}
}

func TestRequestsThatFitNoRoute(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 1, Burst: 2})
	for i, want := range []int{404, 404, 429} {
		if code := b.send(fmt.Sprintf("/backup-%d.zip", i), "192.0.2.1:80").Code; code != want {
			t.Fatalf("guess %d got %d, want %d", i, code, want)
		}
	}
	b.router.HandleFunc("/reports", func(http.ResponseWriter, *http.Request) {}).Methods(http.MethodPost)
	for i, want := range []int{405, 405, 429} {
		if code := b.send("/reports", "192.0.2.3:80").Code; code != want {
			t.Fatalf("wrong method %d got %d, want %d", i, code, want)
		}
	}
}

func TestRedirectOfTheRouter(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 1, Burst: 1})
	b.router.StrictSlash(true)
	b.router.HandleFunc("/products", func(http.ResponseWriter, *http.Request) {})
	for i := 0; i < 3; i++ {
		if code := b.send("/products/", "192.0.2.1:80").Code; code != http.StatusMovedPermanently {
			t.Fatalf("redirect %d was counted: %d", i, code)
		}
	}
	for i, want := range []int{200, 429} {
		if code := b.send("/products", "192.0.2.1:80").Code; code != want {
			t.Fatalf("request %d got %d, want %d", i, code, want)
		}
	}
}

func TestRetryAfter(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 120, Burst: 1})
	b.send("/orders/1", "192.0.2.1:80")
	seconds, err := strconv.Atoi(b.send("/orders/1", "192.0.2.1:80").Header().Get("Retry-After"))
	if err != nil || seconds < 1 {
		t.Fatalf("%d seconds, %v", seconds, err)
	}
}

func TestRefusedRequests(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 1, Burst: 1})
	b.send("/orders/1", "192.0.2.1:80")
	passed := 0
	for i := 0; i < 50; i++ {
		b.now = b.now.Add(time.Second)
		if b.send("/orders/1", "192.0.2.1:80").Code == http.StatusOK {
			passed++
		}
	}
	if passed != 0 {
		t.Fatalf("%d requests passed in less than a minute", passed)
	}
}

func TestFullMemory(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 1, Burst: 1, MaxEntries: 5})
	for i := 0; i < 5; i++ {
		b.now = b.now.Add(time.Millisecond)
		b.send("/orders/1", fmt.Sprintf("192.0.2.%d:80", i))
	}
	b.send("/orders/1", "192.0.2.99:80")
	if code := b.send("/orders/1", "192.0.2.4:80").Code; code != http.StatusTooManyRequests {
		t.Fatalf("a new client gave an old one a new start: %d", code)
	}
}

func TestAddressWithoutAPort(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 1, Burst: 1})
	b.send("/orders/1", "@")
	if code := b.send("/orders/1", "@").Code; code != http.StatusTooManyRequests {
		t.Fatalf("got %d", code)
	}
}

func TestSeveralForwardedHeaders(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 1, Burst: 1, Proxies: proxies()})
	b.send("/orders/1", "10.0.0.1:80", "192.0.2.7", "10.0.0.2")
	if code := b.send("/orders/1", "10.0.0.3:80", "192.0.2.7").Code; code != http.StatusTooManyRequests {
		t.Fatalf("got %d", code)
	}
	if code := b.send("/orders/1", "10.0.0.1:80", "192.0.2.8").Code; code != http.StatusOK {
		t.Fatalf("another client got %d", code)
	}
}

func TestSenderThatIsNoAddress(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 1, Burst: 1, Proxies: proxies()})
	b.send("/orders/1", "@", "192.0.2.7")
	if code := b.send("/orders/1", "@", "192.0.2.8").Code; code != http.StatusTooManyRequests {
		t.Fatalf("got %d", code)
	}
}

func TestProxyInTheLongForm(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 1, Burst: 1, Proxies: proxies()})
	b.send("/orders/1", "[::ffff:10.0.0.1]:80", "192.0.2.7")
	if code := b.send("/orders/1", "[::ffff:10.0.0.1]:80", "192.0.2.8").Code; code != http.StatusOK {
		t.Fatalf("another client got %d", code)
	}
	if code := b.send("/orders/1", "10.0.0.2:80", "192.0.2.7").Code; code != http.StatusTooManyRequests {
		t.Fatalf("the same client got %d", code)
	}
}

func TestManyRequestsAtOnce(t *testing.T) {
	b := build(t, mux.RateLimit{PerMinute: 1, Burst: 10})
	var passed atomic.Int32
	var group sync.WaitGroup
	for i := 0; i < 50; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if b.send("/orders/1", "192.0.2.1:80").Code == http.StatusOK {
				passed.Add(1)
			}
		}()
	}
	group.Wait()
	if passed.Load() != 10 {
		t.Fatalf("%d requests passed, the burst is 10", passed.Load())
	}
}
