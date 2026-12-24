package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"
)

func main() {
	places := map[string]func() error{
		"gorm-sessions":    gormSessions,
		"bank-site":        bankSite,
		"campaign-file":    campaignFile,
		"tenant-store":     tenantStore,
		"compressed-pages": compressedPages,
	}
	if err := places[os.Args[1]](); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func signIn(sessions *scs.SessionManager, cookies ...*http.Cookie) *http.Response {
	r := httptest.NewRequest("GET", "/", nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	sessions.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "user", "ada")
	})).ServeHTTP(w, r)
	return w.Result()
}

func gormSessions() error {
	source, err := os.ReadFile("gormstore/gormstore.go")
	if err != nil {
		return err
	}
	longest, err := strconv.Atoi(regexp.MustCompile(`type:varchar\((\d+)\)`).FindStringSubmatch(string(source))[1])
	if err != nil {
		return err
	}
	token := signIn(scs.New()).Cookies()[0].Value
	if len(token) > longest {
		return fmt.Errorf("a token has %d characters and the column %d", len(token), longest)
	}
	return nil
}

func bankSite() error {
	sessions := scs.New()
	sessions.IdleTimeout = 20 * time.Minute
	first := signIn(sessions).Cookies()
	second := signIn(sessions, first[0]).Cookies()
	if len(second) != 1 || second[0].MaxAge < 1100 {
		return errors.New("the end of the cookie does not move with a click")
	}
	return nil
}

func campaignFile() error {
	sessions := scs.New()
	server := httptest.NewServer(sessions.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "campaign", 7)
		file, err := os.Open("README.md")
		if err != nil {
			panic(err)
		}
		defer file.Close()
		io.Copy(w, file)
	})))
	defer server.Close()
	answer, err := http.Get(server.URL)
	if err != nil {
		return err
	}
	defer answer.Body.Close()
	if len(answer.Cookies()) == 0 {
		return errors.New("the first visit gets no cookie, so the campaign is lost")
	}
	return nil
}

type customer struct{}

type tenants map[string]*memstore.MemStore

func (all tenants) FindCtx(ctx context.Context, token string) ([]byte, bool, error) {
	return all[ctx.Value(customer{}).(string)].Find(token)
}

func (all tenants) CommitCtx(ctx context.Context, token string, b []byte, end time.Time) error {
	return all[ctx.Value(customer{}).(string)].Commit(token, b, end)
}

func (all tenants) Find(string) ([]byte, bool, error) {
	return nil, false, errors.New("which customer?")
}

func (all tenants) Commit(string, []byte, time.Time) error { return errors.New("which customer?") }

func (all tenants) Delete(token string) error {
	for _, one := range all {
		one.Delete(token)
	}
	return nil
}

func tenantStore() error {
	sessions := scs.New()
	sessions.Store = tenants{"north": memstore.New()}
	ctx, err := sessions.Load(context.WithValue(context.Background(), customer{}, "north"), "")
	if err != nil {
		return err
	}
	sessions.Put(ctx, "user", "ada")
	token, _, err := sessions.Commit(ctx)
	if err != nil {
		return err
	}
	ctx, err = sessions.Load(context.WithValue(context.Background(), customer{}, "north"), token)
	if err != nil {
		return err
	}
	if sessions.GetString(ctx, "user") != "ada" {
		return errors.New("the session is lost")
	}
	return nil
}

func compressedPages() error {
	sessions := scs.New()
	w := httptest.NewRecorder()
	w.Header().Add("Vary", "Accept-Encoding")
	sessions.LoadAndSave(http.NotFoundHandler()).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if vary := strings.Join(w.Header().Values("Vary"), ","); !strings.Contains(vary, "Accept-Encoding") {
		return fmt.Errorf("Vary is only %s", vary)
	}
	return nil
}
