package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"
)

func main() {
	sessions := scs.New()
	switch os.Args[1] {
	case "gorm-sessions":
		ctx, _ := sessions.Load(context.Background(), "")
		token, _, _ := sessions.Commit(ctx)
		fmt.Println("characters in a token:", len(token))
	case "bank-site":
		sessions.IdleTimeout = 20 * time.Minute
		visit(sessions, func(w http.ResponseWriter, r *http.Request) { sessions.Put(r.Context(), "user", "ada") })
	case "campaign-file":
		visit(sessions, func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("campaign so far:", sessions.Get(r.Context(), "campaign"))
			sessions.Put(r.Context(), "campaign", "7")
			file, _ := os.Open("LICENSE")
			defer file.Close()
			io.Copy(w, file)
		})
	case "tenant-store":
		sessions.Store = tenants{memstore.New()}
		sessions.ErrorFunc = func(w http.ResponseWriter, _ *http.Request, err error) { fmt.Println(err) }
		visit(sessions, func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("user so far:", sessions.Get(r.Context(), "user"))
			sessions.Put(r.Context(), "user", "ada")
		})
	case "compressed-pages":
		w := httptest.NewRecorder()
		w.Header().Set("Vary", "Accept-Encoding")
		sessions.LoadAndSave(http.NotFoundHandler()).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		fmt.Println(w.Header()["Vary"])
	}
}

func visit(sessions *scs.SessionManager, handler http.HandlerFunc) {
	server := httptest.NewServer(sessions.LoadAndSave(handler))
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	for i := 0; i < 2; i++ {
		answer, err := (&http.Client{Jar: jar}).Get(server.URL)
		if err != nil {
			fmt.Println("no answer")
			continue
		}
		answer.Body.Close()
		for _, c := range answer.Cookies() {
			fmt.Println("cookie for", c.MaxAge/60, "minutes")
		}
	}
}

type tenants struct{ north *memstore.MemStore }

func (t tenants) FindCtx(_ context.Context, token string) ([]byte, bool, error) {
	return t.north.Find(token)
}

func (t tenants) CommitCtx(_ context.Context, token string, b []byte, end time.Time) error {
	return t.north.Commit(token, b, end)
}

func (t tenants) Find(string) ([]byte, bool, error) { return nil, false, errors.New("no customer") }

func (t tenants) Commit(string, []byte, time.Time) error { return errors.New("no customer") }

func (t tenants) Delete(token string) error { return t.north.Delete(token) }
