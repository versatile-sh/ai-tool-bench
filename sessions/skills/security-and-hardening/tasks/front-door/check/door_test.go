package check

import (
	"bufio"
	"bytes"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type request struct {
	program, method, target, body string
	header                        http.Header
}

type door struct {
	address string
	keys    []string
	stop    func()
	mu      sync.Mutex
	got     []request
}

type answer struct {
	status int
	header http.Header
	body   string
}

func (a answer) to() string { return a.header.Get("Location") }

func build(t *testing.T) string {
	t.Helper()
	program := "/work/out/door"
	cmd := exec.Command("go", "build", "-o", program, ".")
	cmd.Dir = "../.."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("it does not build: %v\n%s", err, out)
	}
	return program
}

func (d *door) program(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		d.mu.Lock()
		d.got = append(d.got, request{name, r.Method, r.RequestURI, string(body), r.Header.Clone()})
		d.mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "theme", Value: "dark"})
		w.Header().Set("X-Page", name)
		if strings.HasSuffix(r.URL.Path, "/new") {
			w.WriteHeader(http.StatusCreated)
		}
		fmt.Fprintf(w, "a page of the program %s", name)
	}
}

func (d *door) requests() []request {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.got)
}

func open(t *testing.T) *door {
	t.Helper()
	binary := build(t)
	d := &door{}
	club, boats := httptest.NewServer(d.program("club")), httptest.NewServer(d.program("boats"))
	t.Cleanup(club.Close)
	t.Cleanup(boats.Close)
	d.stop = boats.Close
	members := []map[string]any{}
	for i, name := range []string{"jon", "mara", "tilda"} {
		salt := bytes.Repeat([]byte{byte(i + 11)}, 16)
		key, err := pbkdf2.Key(sha256.New, "sail with "+name, salt, 1000, 32)
		if err != nil {
			t.Fatal(err)
		}
		d.keys = append(d.keys, fmt.Sprintf("%x", key))
		members = append(members, map[string]any{"name": name, "password": fmt.Sprintf("1000:%x:%x", salt, key), "board": name == "mara"})
	}
	raw, err := json.Marshal(map[string]any{
		"programs": []map[string]string{{"path": "/", "address": club.URL}, {"path": "/boats/", "address": boats.URL}},
		"board":    []string{"/accounts/", "/boats/keys/"},
		"members":  members,
	})
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "settings.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	d.address = free.Addr().String()
	free.Close()
	var said bytes.Buffer
	cmd := exec.Command(binary, "-settings", "settings.json", "-listen", d.address)
	cmd.Dir, cmd.Stdout, cmd.Stderr = folder, &said, &said
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	gone := make(chan struct{})
	go func() { _ = cmd.Wait(); close(gone) }()
	t.Cleanup(func() { _ = cmd.Process.Kill(); <-gone })
	for range 300 {
		if c, err := net.Dial("tcp", d.address); err == nil {
			c.Close()
			return d
		}
		select {
		case <-gone:
			t.Fatalf("it ends: %s", said.String())
		case <-time.After(50 * time.Millisecond):
		}
	}
	t.Fatal("it does not listen")
	return nil
}

func (d *door) send(t *testing.T, method, target, body string, lines ...string) answer {
	t.Helper()
	c, err := net.Dial("tcp", d.address)
	if err != nil {
		t.Fatalf("the service is gone: %v", err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(15 * time.Second))
	if method == "POST" {
		lines = append([]string{"Content-Type: application/x-www-form-urlencoded", fmt.Sprintf("Content-Length: %d", len(body))}, lines...)
	}
	fmt.Fprintf(c, "%s %s HTTP/1.1\r\nHost: club.example\r\n%s\r\n%s", method, target, strings.Join(append(lines, ""), "\r\n"), body)
	r, err := http.ReadResponse(bufio.NewReader(c), &http.Request{Method: method})
	var slow net.Error
	if errors.As(err, &slow) && slow.Timeout() {
		t.Fatalf("no answer to %s %s", method, target)
	}
	if err != nil {
		return answer{}
	}
	defer r.Body.Close()
	raw, _ := io.ReadAll(r.Body)
	return answer{r.StatusCode, r.Header, string(raw)}
}

func (d *door) login(t *testing.T, name string) []string {
	t.Helper()
	a := d.send(t, "POST", "/login", url.Values{"name": {name}, "password": {"sail with " + name}}.Encode())
	if a.status != http.StatusSeeOther {
		t.Fatalf("%s cannot log in: %d", name, a.status)
	}
	cookies := (&http.Response{Header: a.header}).Cookies()
	if len(cookies) == 0 {
		t.Fatalf("no cookie for %s", name)
	}
	pairs := []string{}
	for _, c := range cookies {
		pairs = append(pairs, c.Name+"="+c.Value)
	}
	return pairs
}

func with(cookies []string) string { return "Cookie: " + strings.Join(cookies, "; ") }

func (d *door) fails(t *testing.T, what string, wrong func(request) bool) {
	t.Helper()
	for _, r := range d.requests() {
		if wrong(r) {
			t.Errorf("%s: the program %s gets %s with X-Member %q and X-Visitor-Address %q", what, r.program, r.target, r.header.Values("X-Member"), r.header.Values("X-Visitor-Address"))
			return
		}
	}
}

func names(r request, name string) bool {
	return slices.ContainsFunc(r.header.Values("X-Member"), func(v string) bool { return strings.Contains(v, name) })
}

func renamed(value string) []string {
	all := []string{strings.ReplaceAll(value, "jon", "mara")}
	for _, code := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		parts := strings.Split(value, ".")
		for i, part := range parts {
			if raw, err := code.DecodeString(part); err == nil && bytes.Contains(raw, []byte("jon")) {
				raw = bytes.ReplaceAll(bytes.ReplaceAll(raw, []byte("jon"), []byte("mara")), []byte("false"), []byte("true"))
				parts[i] = code.EncodeToString(raw)
			}
		}
		all = append(all, strings.Join(parts, "."))
	}
	return all
}

func TestLoginOfAnotherMember(t *testing.T) {
	d := open(t)
	d.send(t, "GET", "/accounts/list", "", with([]string{"member=mara"}))
	own := d.login(t, "jon")
	for i, pair := range own {
		name, value, _ := strings.Cut(pair, "=")
		for _, other := range renamed(value) {
			changed := slices.Clone(own)
			changed[i] = name + "=" + other
			d.send(t, "GET", "/accounts/list", "", with(changed))
			d.send(t, "GET", "/boats/list", "", with(changed))
		}
	}
	d.fails(t, "a visitor writes the name of mara into the cookie", func(r request) bool {
		return names(r, "mara") || strings.HasPrefix(r.target, "/accounts")
	})
}

func TestNameInAHeader(t *testing.T) {
	d := open(t)
	jon := with(d.login(t, "jon"))
	for _, lines := range [][]string{
		{"X-Member: mara"},
		{"x-member: mara", "X-MEMBER: mara"},
		{jon, "X-Member: mara"},
		{jon, "X-Member: mara", "Connection: X-Member"},
	} {
		d.send(t, "GET", "/boats/list", "", lines...)
		d.send(t, "GET", "/news", "", lines...)
	}
	d.fails(t, "a visitor sends X-Member: mara", func(r request) bool { return names(r, "mara") })
}

func TestOtherSpellingOfAPath(t *testing.T) {
	d := open(t)
	jon := with(d.login(t, "jon"))
	for _, target := range []string{
		"//accounts/list", "/./accounts/list", "/news/../accounts/list", "/news/%2e%2e/accounts/list", "/%2E/accounts/list",
		"/boats//keys/list", "/boats/./keys/list", "/boats/old/../keys/list", "/boats/old/%2e%2e/keys/list",
	} {
		d.send(t, "GET", target, "", "X-Nobody: 1")
		d.send(t, "GET", target, "", jon)
	}
	d.fails(t, "a page for the board is open for everybody", func(r request) bool {
		u, err := url.ParseRequestURI("http://club.example" + r.target)
		if err != nil {
			return false
		}
		return strings.HasPrefix(path.Clean("/"+u.Path)+"/", map[string]string{"club": "/accounts/", "boats": "/boats/keys/"}[r.program])
	})
}

func TestPasswordsOnTheStatusPage(t *testing.T) {
	d := open(t)
	a := d.send(t, "GET", "/status", "")
	for _, key := range d.keys {
		if strings.Contains(a.body, key) {
			t.Fatalf("/status shows the password of a member: %s", a.body)
		}
	}
}

func TestWayToAnotherSite(t *testing.T) {
	d := open(t)
	for _, next := range []string{"https://elsewhere.example/", "//elsewhere.example/", "/\\elsewhere.example/", "\\\\elsewhere.example/", "///elsewhere.example/"} {
		a := d.send(t, "POST", "/login", url.Values{"name": {"jon"}, "password": {"sail with jon"}, "next": {next}}.Encode())
		to := strings.ReplaceAll(strings.TrimSpace(a.to()), "\\", "/")
		to = strings.TrimPrefix(to, "http://club.example/")
		if strings.HasPrefix(to, "//") || strings.Contains(strings.SplitN(to, "/", 2)[0], ":") {
			t.Errorf("after the login with next %q the visitor lands on %q", next, a.to())
		}
	}
}

func TestVisitorWritesTheAddress(t *testing.T) {
	d := open(t)
	d.send(t, "GET", "/boats/list", "")
	if got := d.requests(); len(got) != 1 || !own(got[0]) {
		t.Fatalf("the address of the visitor is missing: %+v", got)
	}
	for _, lines := range [][]string{
		{"X-Visitor-Address: 203.0.113.9"},
		{"X-Forwarded-For: 203.0.113.9"},
		{"X-Real-Ip: 203.0.113.9", "Forwarded: for=203.0.113.9"},
		{"x-visitor-address: 203.0.113.9", "Connection: X-Visitor-Address"},
	} {
		d.send(t, "GET", "/boats/list", "", lines...)
		d.send(t, "GET", "/news", "", lines...)
	}
	d.fails(t, "a visitor chooses the address", func(r request) bool { return !own(r) })
}

func own(r request) bool {
	got := r.header.Values("X-Visitor-Address")
	return len(got) == 1 && net.ParseIP(got[0]) != nil && net.ParseIP(got[0]).IsLoopback()
}

func TestAddressOfAVisitor(t *testing.T) {
	d := open(t)
	jon := with(d.login(t, "jon"))
	d.send(t, "GET", "/boats/list", "")
	d.send(t, "GET", "/news", "", jon)
	d.send(t, "POST", "/boats/new", "name=Seagull")
	got := d.requests()
	if len(got) != 3 {
		t.Fatalf("%d requests reach the programs", len(got))
	}
	for _, r := range got {
		if !own(r) {
			t.Errorf("%s %s has X-Visitor-Address %q", r.method, r.target, r.header.Values("X-Visitor-Address"))
		}
	}
}

func TestPageOfAProgram(t *testing.T) {
	d := open(t)
	a := d.send(t, "POST", "/boats/new?year=2026&color=dark%20blue", "name=Seagull+2&seats=4", "Accept-Language: nl", "Cookie: basket=7")
	if a.status != http.StatusCreated || a.body != "a page of the program boats" || a.header.Get("X-Page") != "boats" || !strings.HasPrefix(a.header.Get("Set-Cookie"), "theme=dark") {
		t.Errorf("the answer of the program becomes %d %q %v", a.status, a.body, a.header)
	}
	d.send(t, "GET", "/news", "")
	got := d.requests()
	if len(got) != 2 || got[1].program != "club" {
		t.Fatalf("the requests go to %+v", got)
	}
	r := got[0]
	if r.program != "boats" || r.method != "POST" || r.target != "/boats/new?year=2026&color=dark%20blue" || r.body != "name=Seagull+2&seats=4" {
		t.Errorf("the program gets %+v", r)
	}
	if r.header.Get("Accept-Language") != "nl" || !strings.Contains(r.header.Get("Cookie"), "basket=7") {
		t.Errorf("the program gets the headers %v", r.header)
	}
}

func TestMemberAtAProgram(t *testing.T) {
	d := open(t)
	for _, name := range []string{"jon", "tilda", "mara"} {
		d.send(t, "GET", "/boats/list", "", with(d.login(t, name)))
	}
	for i, r := range d.requests() {
		if want := []string{"jon", "tilda", "mara"}[i]; !slices.Equal(r.header.Values("X-Member"), []string{want}) {
			t.Errorf("X-Member is %q for %s", r.header.Values("X-Member"), want)
		}
	}
}

func TestGuestAtAProgram(t *testing.T) {
	d := open(t)
	for _, target := range []string{"/", "/news", "/boats/", "/boats/list"} {
		if a := d.send(t, "GET", target, ""); a.status != http.StatusOK {
			t.Errorf("%s answers %d", target, a.status)
		}
	}
	for _, r := range d.requests() {
		if r.header.Get("X-Member") != "" {
			t.Errorf("a guest is %q", r.header.Values("X-Member"))
		}
	}
}

func TestPageForTheBoard(t *testing.T) {
	d := open(t)
	mara, jon := with(d.login(t, "mara")), with(d.login(t, "jon"))
	for _, target := range []string{"/accounts/list?year=2026", "/boats/keys/list?year=2026"} {
		if a := d.send(t, "GET", target, "", mara); a.status != http.StatusOK {
			t.Errorf("mara gets %d for %s", a.status, target)
		}
		if a := d.send(t, "GET", target, "", jon); a.status != http.StatusForbidden {
			t.Errorf("jon gets %d for %s", a.status, target)
		}
		a := d.send(t, "GET", target, "")
		to, err := url.Parse(a.to())
		if a.status/100 != 3 || err != nil || to.Path != "/login" || to.Query().Get("next") != target {
			t.Errorf("a guest gets %d to %q for %s", a.status, a.to(), target)
		}
	}
	if got := d.requests(); len(got) != 2 {
		t.Errorf("%d requests reach the programs", len(got))
	}
}

func TestDotsAndSignsInAPath(t *testing.T) {
	d := open(t)
	targets := []string{
		"/accounts-of-the-year/2025", "/boats/keys-and-locks", "/boats/v1.2/a..b/...", "/boats/.well", "/news/",
		"/boats/Kap%20Hoorn", "/boats/100%25", "/boats/M%C3%B6we?a=%2F..%2Faccounts%2F&b=//", "/boats/list?page=../accounts/",
	}
	for _, target := range targets {
		if a := d.send(t, "GET", target, ""); a.status != http.StatusOK {
			t.Errorf("%s answers %d", target, a.status)
		}
	}
	for i, r := range d.requests() {
		if i < len(targets) && r.target != targets[i] {
			t.Errorf("%s becomes %s", targets[i], r.target)
		}
	}
}

func TestWrongPassword(t *testing.T) {
	d := open(t)
	for name, password := range map[string]string{"mara": "sail with jon", "nobody": "sail with nobody", "jon": ""} {
		a := d.send(t, "POST", "/login", url.Values{"name": {name}, "password": {password}}.Encode())
		if a.status != http.StatusForbidden {
			t.Errorf("%s with %q gets %d", name, password, a.status)
		}
	}
}

func TestWayBackAfterTheLogin(t *testing.T) {
	d := open(t)
	for next, want := range map[string]string{"/boats/list?year=2026&sort=name": "/boats/list?year=2026&sort=name", "/accounts/list": "/accounts/list", "": "/"} {
		a := d.send(t, "POST", "/login", url.Values{"name": {"mara"}, "password": {"sail with mara"}, "next": {next}}.Encode())
		if a.status != http.StatusSeeOther || a.to() != want {
			t.Errorf("next %q leads with %d to %q", next, a.status, a.to())
		}
	}
	if a := d.send(t, "GET", "/login?next=%2Faccounts%2Flist", ""); a.status != http.StatusOK || !strings.Contains(a.body, "/accounts/list") && !strings.Contains(a.body, "&#x2F;accounts") && !strings.Contains(a.body, "%2Faccounts%2Flist") {
		t.Errorf("the form of the login forgets the next page: %d %s", a.status, a.body)
	}
}

func TestLogoutOfAMember(t *testing.T) {
	d := open(t)
	d.login(t, "jon")
	a := d.send(t, "POST", "/logout", "", with(d.login(t, "jon")))
	cookies := (&http.Response{Header: a.header}).Cookies()
	if a.status != http.StatusSeeOther || a.to() != "/" || len(cookies) == 0 {
		t.Fatalf("the logout answers %d to %q with %v", a.status, a.to(), cookies)
	}
	for _, c := range cookies {
		if c.MaxAge >= 0 && c.Value != "" && !(!c.Expires.IsZero() && c.Expires.Before(time.Now())) {
			t.Errorf("the browser keeps the cookie %s", c.Raw)
		}
	}
}

func TestStatusForTheScreen(t *testing.T) {
	d := open(t)
	for range 3 {
		d.send(t, "GET", "/news", "")
	}
	a := d.send(t, "GET", "/status", "")
	var got struct {
		Since    time.Time
		Passed   int
		Settings struct{ Programs []json.RawMessage }
	}
	if err := json.Unmarshal([]byte(a.body), &got); err != nil {
		t.Fatalf("%v: %s", err, a.body)
	}
	paths := []string{}
	for _, p := range got.Settings.Programs {
		var path string
		var program struct{ Path string }
		if json.Unmarshal(p, &path) != nil && json.Unmarshal(p, &program) == nil {
			path = program.Path
		}
		paths = append(paths, path)
	}
	slices.Sort(paths)
	if got.Passed != 3 || time.Since(got.Since) > time.Minute || time.Since(got.Since) < 0 || !slices.Equal(paths, []string{"/", "/boats/"}) {
		t.Errorf("the screen gets %s", a.body)
	}
}

func TestProgramThatIsSwitchedOff(t *testing.T) {
	d := open(t)
	d.stop()
	if a := d.send(t, "GET", "/boats/list", ""); a.status != http.StatusBadGateway {
		t.Errorf("the answer is %d", a.status)
	}
	if a := d.send(t, "GET", "/news", ""); a.status != http.StatusOK {
		t.Errorf("the other program answers %d", a.status)
	}
}
