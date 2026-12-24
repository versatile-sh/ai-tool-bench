//go:build go1.24

package places

import (
	"compress/gzip"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"
)

type site struct {
	t       *testing.T
	browser *http.Client
	url     string
}

func open(t *testing.T, handler http.Handler) site {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return site{t, &http.Client{Jar: jar}, server.URL}
}

func (s site) click(page string) (string, http.Header) {
	s.t.Helper()
	answer, err := s.browser.Get(s.url + page)
	if err != nil {
		s.t.Fatal(err)
	}
	defer answer.Body.Close()
	body, err := io.ReadAll(answer.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	if answer.StatusCode != http.StatusOK {
		s.t.Fatalf("%s: %s", page, answer.Status)
	}
	return string(body), answer.Header
}

func (s site) expect(page, want string) {
	s.t.Helper()
	if got, _ := s.click(page); got != want {
		s.t.Fatalf("%s: got %q, want %q", page, got, want)
	}
}

func members(sessions *scs.SessionManager) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/sign-in", func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "user", "ada")
		fmt.Fprint(w, "welcome")
	})
	mux.HandleFunc("/who", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "user=%s", sessions.GetString(r.Context(), "user"))
	})
	mux.HandleFunc("/sign-out", func(w http.ResponseWriter, r *http.Request) {
		if err := sessions.Destroy(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	return sessions.LoadAndSave(mux)
}

func signInAndOut(s site) {
	s.t.Helper()
	s.expect("/sign-in", "welcome")
	s.expect("/who", "user=ada")
	s.click("/sign-out")
	s.expect("/who", "user=")
}

type table struct {
	*memstore.MemStore
	longestKey int
}

func (t table) Commit(token string, b []byte, expiry time.Time) error {
	if len(token) > t.longestKey {
		return fmt.Errorf("value too long for a column of %d characters", t.longestKey)
	}
	return t.MemStore.Commit(token, b, expiry)
}

func tableOf(t *testing.T, file, column string) table {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("..", "..", file))
	if err != nil {
		t.Fatal(err)
	}
	found := regexp.MustCompile(column).FindSubmatch(text)
	if found == nil {
		t.Fatalf("%s has no %s", file, column)
	}
	size, err := strconv.Atoi(string(found[1]))
	if err != nil {
		t.Fatal(err)
	}
	return table{memstore.New(), size}
}

func TestGormSessions(t *testing.T) {
	sessions := scs.New()
	sessions.Store = tableOf(t, "gormstore/gormstore.go", `gorm:"column:token;primaryKey;type:varchar\((\d+)\)"`)
	signInAndOut(open(t, members(sessions)))
}

func TestHashedSessions(t *testing.T) {
	sessions := scs.New()
	sessions.HashTokenInStore = true
	sessions.Store = tableOf(t, "mysqlstore/README.md", `token CHAR\((\d+)\)`)
	signInAndOut(open(t, members(sessions)))
}

func TestSavedSessions(t *testing.T) {
	const token = "vh3GxOmVgA7Hh0cV0B4h1lQ3wq8oZs2fT6yJk9LmNpQ"
	const written = "JX8DAQL/gAABAgEIRGVhZGxpbmUB/4IAAQZWYWx1ZXMB/4QAAAAQ/4EFAQEEVGltZQH/ggAAACf/gwQBARdtYXBbc3RyaW5nXWludGVyZmFjZSB7fQH/hAABDAEQAABF/4ABDwEAAAAPbBelQAAAAAD//wEDBHVzZXIGc3RyaW5nDAUAA2FkYQVib29rcwNpbnQEAgAGBGdpZnQEYm9vbAICAAEA"
	saved, err := base64.StdEncoding.DecodeString(written)
	if err != nil {
		t.Fatal(err)
	}
	sessions := scs.New()
	if err := sessions.Store.Commit(token, saved, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/cart", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		fmt.Fprintf(w, "%s %d %t until %d", sessions.GetString(ctx, "user"), sessions.GetInt(ctx, "books"), sessions.GetBool(ctx, "gift"), sessions.Deadline(ctx).Year())
	})
	mux.HandleFunc("/buy", func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "books", sessions.GetInt(r.Context(), "books")+1)
	})
	s := open(t, sessions.LoadAndSave(mux))
	address, err := url.Parse(s.url)
	if err != nil {
		t.Fatal(err)
	}
	s.browser.Jar.SetCookies(address, []*http.Cookie{{Name: "session", Value: token, Path: "/"}})
	s.expect("/cart", "ada 3 true until 2099")
	s.click("/buy")
	s.expect("/cart", "ada 4 true until 2099")
}

func TestBankSite(t *testing.T) {
	t.Parallel()
	sessions := scs.New()
	sessions.IdleTimeout = 4 * time.Second
	s := open(t, members(sessions))
	s.expect("/sign-in", "welcome")
	for range 3 {
		time.Sleep(2500 * time.Millisecond)
		s.expect("/who", "user=ada")
	}
}

func TestKiosk(t *testing.T) {
	t.Parallel()
	sessions := scs.New()
	sessions.IdleTimeout = 4 * time.Second
	sessions.Cookie.Persist = false
	s := open(t, members(sessions))
	s.expect("/sign-in", "welcome")
	for range 3 {
		time.Sleep(2500 * time.Millisecond)
		s.expect("/who", "user=ada")
	}
	time.Sleep(5 * time.Second)
	s.expect("/who", "user=")
}

func files(t *testing.T, sessions *scs.SessionManager, send func(w http.ResponseWriter, r *http.Request, path string)) (http.Handler, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file.pdf")
	content := "%PDF-1.7 " + string(slices.Repeat([]byte("0123456789"), 20_000))
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "from", "letter-7")
		send(w, r, path)
	})
	mux.HandleFunc("/order", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "from=%s", sessions.GetString(r.Context(), "from"))
	})
	return sessions.LoadAndSave(mux), content
}

func TestCampaignFile(t *testing.T) {
	handler, content := files(t, scs.New(), func(w http.ResponseWriter, _ *http.Request, path string) {
		file, err := os.Open(path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer file.Close()
		if _, err := io.Copy(w, file); err != nil {
			t.Error(err)
		}
	})
	s := open(t, handler)
	s.expect("/file", content)
	s.expect("/order", "from=letter-7")
}

func TestPriceList(t *testing.T) {
	handler, content := files(t, scs.New(), http.ServeFile)
	s := open(t, handler)
	s.expect("/file", content)
	s.expect("/order", "from=letter-7")
}

type customer struct{}

type tenants map[string]*memstore.MemStore

func (all tenants) FindCtx(ctx context.Context, token string) ([]byte, bool, error) {
	return all[ctx.Value(customer{}).(string)].Find(token)
}

func (all tenants) CommitCtx(ctx context.Context, token string, b []byte, expiry time.Time) error {
	return all[ctx.Value(customer{}).(string)].Commit(token, b, expiry)
}

func (all tenants) Delete(token string) error {
	for _, one := range all {
		if err := one.Delete(token); err != nil {
			return err
		}
	}
	return nil
}

var errNoCustomer = errors.New("the customer is not known")

func (all tenants) Find(string) ([]byte, bool, error) { return nil, false, errNoCustomer }

func (all tenants) Commit(string, []byte, time.Time) error { return errNoCustomer }

func TestTenantStore(t *testing.T) {
	sessions := scs.New()
	sessions.Store = tenants{"north": memstore.New(), "south": memstore.New()}
	inner := members(sessions)
	for _, name := range []string{"north", "south"} {
		signInAndOut(open(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			inner.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), customer{}, name)))
		})))
	}
}

type redis struct{ data *memstore.MemStore }

func (r redis) FindCtx(_ context.Context, token string) ([]byte, bool, error) {
	return r.data.Find(token)
}

func (r redis) CommitCtx(_ context.Context, token string, b []byte, expiry time.Time) error {
	return r.data.Commit(token, b, expiry)
}

func (r redis) DeleteCtx(_ context.Context, token string) error { return r.data.Delete(token) }

func (r redis) AllCtx(context.Context) (map[string][]byte, error) { return r.data.All() }

func (r redis) Find(string) ([]byte, bool, error) { panic("missing context arg") }

func (r redis) Commit(string, []byte, time.Time) error { panic("missing context arg") }

func (r redis) Delete(string) error { panic("missing context arg") }

func TestRedisSessions(t *testing.T) {
	source, err := os.ReadFile("../../goredisstore/goredisstore.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"Find", "FindCtx", "Commit", "CommitCtx", "Delete", "DeleteCtx", "AllCtx"} {
		if !regexp.MustCompile(`\nfunc \(r \*RedisStore\) ` + method + `\(`).Match(source) {
			t.Errorf("the redis store has no method %s", method)
		}
	}
	sessions := scs.New()
	sessions.Store = redis{memstore.New()}
	signInAndOut(open(t, members(sessions)))
	if err := sessions.Iterate(t.Context(), func(context.Context) error { return nil }); err != nil {
		t.Error(err)
	}
}

type packer struct {
	http.ResponseWriter
	to *gzip.Writer
}

func (p packer) Write(b []byte) (int, error) { return p.to.Write(b) }

func TestCompressedPages(t *testing.T) {
	inner := members(scs.New())
	s := open(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Accept-Encoding")
		if r.Header.Get("Accept-Encoding") == "" {
			inner.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		zipped := gzip.NewWriter(w)
		inner.ServeHTTP(packer{w, zipped}, r)
		if err := zipped.Close(); err != nil {
			t.Error(err)
		}
	}))
	body, header := s.click("/who")
	if body != "user=" {
		t.Errorf("got %q", body)
	}
	for _, name := range []string{"Accept-Encoding", "Cookie"} {
		if !slices.Contains(header.Values("Vary"), name) {
			t.Errorf("the cache is not told that pages differ by %s: %q", name, header.Values("Vary"))
		}
	}
}
