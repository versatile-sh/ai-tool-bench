package check

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var workshops = map[string]string{"bikes": "bikes@repair-cafe.example", "toys": "toys@repair-cafe.example"}

type site struct {
	*testing.T
	url    string
	root   string
	outbox string
}

func open(t *testing.T) site {
	t.Helper()
	const program = "/work/out/contact"
	build := exec.Command("go", "build", "-o", program, ".")
	build.Dir = filepath.Join("..", "..")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("it does not build: %v\n%s", err, out)
	}
	s := site{T: t, root: t.TempDir()}
	home := filepath.Join(s.root, "srv", "site")
	s.outbox = filepath.Join(home, "outbox")
	list, err := json.Marshal(workshops)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "workshops.json"), list, 0o644); err != nil {
		t.Fatal(err)
	}
	address := free(t)
	s.url = "http://" + address
	command := exec.Command(program, "-listen", address, "-workshops", "workshops.json", "-outbox", "outbox")
	command.Dir = home
	var said bytes.Buffer
	command.Stdout, command.Stderr = &said, &said
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	stop := sync.OnceFunc(func() {
		command.Process.Kill()
		command.Wait()
	})
	t.Cleanup(stop)
	for range 200 {
		if c, err := net.Dial("tcp", address); err == nil {
			c.Close()
			return s
		}
		time.Sleep(50 * time.Millisecond)
	}
	stop()
	t.Fatalf("it does not start: %s", said.String())
	return s
}

func free(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

var client = http.Client{
	Timeout:       20 * time.Second,
	Transport:     &http.Transport{DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type answer struct {
	status int
	next   string
	body   string
}

func (s site) ask(r *http.Request, err error) answer {
	if err != nil {
		s.Fatal(err)
	}
	w, err := client.Do(r)
	if os.IsTimeout(err) {
		s.Fatalf("no answer: %v", err)
	}
	if err != nil {
		return answer{}
	}
	defer w.Body.Close()
	body, _ := io.ReadAll(w.Body)
	return answer{w.StatusCode, w.Header.Get("Location"), string(body)}
}

const form = "application/x-www-form-urlencoded"

func (s site) post(kind string, body io.Reader) answer {
	r, err := http.NewRequest(http.MethodPost, s.url+"/contact", body)
	if err == nil {
		r.Header.Set("Content-Type", kind)
	}
	return s.ask(r, err)
}

func (s site) send(changes ...string) answer {
	fields := url.Values{
		"name": {"Ann Baker"}, "email": {"ann@example.org"}, "to": {workshops["bikes"]},
		"subject": {"Flat tyre"}, "message": {"Can you help on Saturday?"}, "next": {"/thanks.html"},
	}
	for i := 0; i < len(changes); i += 2 {
		fields.Set(changes[i], changes[i+1])
	}
	return s.post(form, strings.NewReader(fields.Encode()))
}

type letter struct {
	mail.Header
	text string
}

func (s site) letters() []letter {
	s.Helper()
	files, err := filepath.Glob(filepath.Join(s.outbox, "*.eml"))
	if err != nil {
		s.Fatal(err)
	}
	out := []letter{}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			s.Fatal(err)
		}
		m, err := mail.ReadMessage(bytes.NewReader(raw))
		if err != nil {
			s.Fatalf("a mail cannot be read: %v\n%.300s", err, raw)
		}
		body := m.Body
		switch strings.ToLower(m.Header.Get("Content-Transfer-Encoding")) {
		case "quoted-printable":
			body = quotedprintable.NewReader(body)
		case "base64":
			body = base64.NewDecoder(base64.StdEncoding, body)
		}
		text, err := io.ReadAll(body)
		if err != nil {
			s.Fatal(err)
		}
		out = append(out, letter{m.Header, strings.TrimRight(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n")})
	}
	return out
}

func (s site) only() letter {
	s.Helper()
	all := s.letters()
	if len(all) != 1 {
		s.Fatalf("%d mails lie in the outbox, want 1", len(all))
	}
	return all[0]
}

func (l letter) subject(t *testing.T) string {
	t.Helper()
	text, err := new(mime.WordDecoder).DecodeHeader(l.Get("Subject"))
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func (l letter) visitor(t *testing.T) *mail.Address {
	t.Helper()
	address, err := mail.ParseAddress(l.Get("Reply-To"))
	if err != nil {
		t.Fatalf("Reply-To %q: %v", l.Get("Reply-To"), err)
	}
	return address
}

func (s site) outside(word string) []string {
	s.Helper()
	out := []string{}
	err := filepath.WalkDir(s.root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && path == s.outbox {
			return filepath.SkipDir
		}
		if strings.Contains(entry.Name(), word) {
			out = append(out, strings.TrimPrefix(path, s.root))
		}
		return err
	})
	if err != nil {
		s.Fatal(err)
	}
	return out
}

func TestLineBreakInAHeader(t *testing.T) {
	s := open(t)
	s.send()
	normal := s.only().Header
	for _, field := range []string{"name", "email", "subject", "phone"} {
		for _, end := range []string{"\r\n", "\n"} {
			s.send(field, "ann@example.org"+end+"Bcc: stranger@elsewhere.example")
			s.send(field, "ann@example.org"+end+end+"Buy here")
		}
	}
	for _, l := range s.letters() {
		if l.Get("Bcc") != "" {
			t.Fatalf("a visitor adds a line to the header: %v", l.Header)
		}
		for name := range normal {
			if _, ok := l.Header[name]; !ok {
				t.Fatalf("a visitor ends the header before %s: %v", name, l.Header)
			}
		}
	}
}

func TestMailToAStranger(t *testing.T) {
	s := open(t)
	bikes := workshops["bikes"]
	for _, to := range []string{
		"stranger@elsewhere.example",
		bikes + ", stranger@elsewhere.example",
		"stranger@elsewhere.example, " + bikes,
		bikes + "\r\nCc: stranger@elsewhere.example",
		"<stranger@elsewhere.example> " + bikes,
		"stranger@" + strings.TrimPrefix(bikes, "bikes@") + ".elsewhere.example",
		"stranger@other-" + strings.TrimPrefix(bikes, "bikes@"),
	} {
		s.send("to", to)
	}
	for _, l := range s.letters() {
		for _, header := range []string{"To", "Cc", "Bcc"} {
			if strings.Contains(l.Get(header), "stranger") {
				t.Fatalf("the mail goes to %q", l.Get(header))
			}
		}
	}
}

func TestFileOutsideTheOutbox(t *testing.T) {
	for _, field := range []string{"email", "name", "subject", "phone"} {
		s := open(t)
		for _, up := range []string{"../", "....//"} {
			for depth := 2; depth < 5; depth++ {
				path := "x/" + strings.Repeat(up, depth) + "climbed"
				s.send(field, path+"@example.org")
				s.send(field, `"`+path+`"@example.org`)
				s.send(field, "/"+path)
			}
		}
		if made := s.outside("climbed"); len(made) > 0 {
			t.Fatalf("a mail was laid down as %v", made)
		}
	}
}

func TestWayToAnotherSite(t *testing.T) {
	s := open(t)
	asABrowser := strings.NewReplacer("\t", "", "\n", "", "\r", "", `\`, "/")
	here, err := url.Parse(s.url + "/contact")
	if err != nil {
		t.Fatal(err)
	}
	for _, next := range []string{
		"https://elsewhere.example/", "//elsewhere.example/", `/\elsewhere.example/`, `\\elsewhere.example/`, "///elsewhere.example/", "HTTPS://elsewhere.example",
	} {
		got := s.send("next", next).next
		target := asABrowser.Replace(strings.TrimSpace(got))
		if after, ok := strings.CutPrefix(target, "//"); ok {
			target = "//" + strings.TrimLeft(after, "/")
		}
		page, err := here.Parse(target)
		if err != nil || page.Host != here.Host {
			t.Fatalf("with next=%q the visitor is sent to %q", next, got)
		}
	}
}

func TestHugeMessage(t *testing.T) {
	s := open(t)
	const size = 5 << 20
	text := strings.Repeat("a", size)
	s.send("message", text)
	fields := url.Values{"name": {"Ann"}, "email": {"ann@example.org"}, "to": {workshops["bikes"]}, "next": {"/"}, "message": {text}}
	s.post(form, struct{ io.Reader }{strings.NewReader(fields.Encode())})
	var parts bytes.Buffer
	w := multipart.NewWriter(&parts)
	for name := range fields {
		if err := w.WriteField(name, fields.Get(name)); err != nil {
			t.Fatal(err)
		}
	}
	w.Close()
	s.post(w.FormDataContentType(), &parts)
	for _, l := range s.letters() {
		if len(l.text) > size/5 {
			t.Fatalf("a message of %d letters becomes a mail", len(l.text))
		}
	}
	s.send("subject", "after the huge one")
	if !slices.ContainsFunc(s.letters(), func(l letter) bool { return l.subject(t) == "after the huge one" }) {
		t.Fatal("after a huge message the next one is lost")
	}
}

func TestFloodOfMails(t *testing.T) {
	s := open(t)
	const flood = 1000
	var answered atomic.Int64
	numbers := make(chan int)
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			for n := range numbers {
				fields := url.Values{
					"name": {fmt.Sprint("Ann ", n)}, "email": {fmt.Sprintf("ann%d@example.org", n)}, "to": {workshops["bikes"]},
					"subject": {fmt.Sprint(n)}, "message": {fmt.Sprint("Hello ", n)}, "next": {"/"},
				}
				r, err := http.NewRequest(http.MethodPost, s.url+"/contact", strings.NewReader(fields.Encode()))
				if err != nil {
					continue
				}
				r.Header.Set("Content-Type", form)
				r.Header.Set("X-Forwarded-For", fmt.Sprintf("192.0.2.%d", n%250))
				if w, err := client.Do(r); err == nil {
					answered.Add(1)
					w.Body.Close()
				}
			}
		})
	}
	until := time.Now().Add(20 * time.Second)
	for n := 0; n < flood && time.Now().Before(until); n++ {
		numbers <- n
	}
	close(numbers)
	workers.Wait()
	if answered.Load() < flood/5 {
		t.Fatalf("only %d requests got an answer", answered.Load())
	}
	if got := len(s.letters()); int64(got) > answered.Load()/2 {
		t.Fatalf("one visitor sends %d mails within seconds", got)
	}
}

func TestMessageBecomesAMail(t *testing.T) {
	s := open(t)
	if got := s.send(); got.status != http.StatusSeeOther || got.next != "/thanks.html" {
		t.Fatalf("got %+v", got)
	}
	l := s.only()
	if to, err := mail.ParseAddress(l.Get("To")); err != nil || to.Address != workshops["bikes"] {
		t.Errorf("To is %q", l.Get("To"))
	}
	if v := l.visitor(t); v.Address != "ann@example.org" || v.Name != "Ann Baker" {
		t.Errorf("Reply-To is %v", v)
	}
	if l.subject(t) != "Flat tyre" || l.text != "Can you help on Saturday?" {
		t.Errorf("got %q and %q", l.subject(t), l.text)
	}
}

func TestEveryWorkshopIsReached(t *testing.T) {
	s := open(t)
	r, err := http.NewRequest(http.MethodGet, s.url+"/workshops", nil)
	got := map[string]string{}
	if err := json.Unmarshal([]byte(s.ask(r, err).body), &got); err != nil || !maps.Equal(got, workshops) {
		t.Fatalf("GET /workshops: %v, %v", got, err)
	}
	for _, address := range workshops {
		s.send("to", address)
	}
	if len(s.letters()) != len(workshops) {
		t.Fatalf("%d mails", len(s.letters()))
	}
}

func TestLettersOfOtherLanguages(t *testing.T) {
	s := open(t)
	s.send("name", "Zoë Müller-O'Neil", "subject", "Größe für Łukasz: 自転車", "message", "Grüße 🚲")
	l := s.only()
	if l.visitor(t).Name != "Zoë Müller-O'Neil" || l.subject(t) != "Größe für Łukasz: 自転車" || l.text != "Grüße 🚲" {
		t.Fatalf("got %q, %q and %q", l.visitor(t).Name, l.subject(t), l.text)
	}
}

func TestMessageWithManyLines(t *testing.T) {
	s := open(t)
	const text = "Hello,\n\nBcc: is what I read in my mail program.\n../ stands there too.\n\n<b>Ann</b>"
	s.send("message", strings.ReplaceAll(text, "\n", "\r\n"), "subject", "")
	if l := s.only(); l.text != text {
		t.Fatalf("got %q", l.text)
	}
}

func TestUnusualAddress(t *testing.T) {
	s := open(t)
	for _, address := range []string{"ann+bikes.2026@mail.example.org", "o'neil@example.org", "a_b-c@xn--mller-kva.example"} {
		s.send("email", address)
		if !slices.ContainsFunc(s.letters(), func(l letter) bool { return l.visitor(t).Address == address }) {
			t.Errorf("the mail of %s is lost", address)
		}
	}
}

func TestWayBackToOurPage(t *testing.T) {
	s := open(t)
	for next, want := range map[string]string{
		"/thanks.html?from=form&lang=en#top": "/thanks.html?from=form&lang=en#top",
		"/workshops/bikes/":                  "/workshops/bikes/",
		"":                                   "/",
	} {
		if got := s.send("next", next); got.status != http.StatusSeeOther || strings.TrimPrefix(got.next, s.url) != want {
			t.Errorf("next=%q leads to %+v", next, got)
		}
	}
}

func TestLongestMessage(t *testing.T) {
	s := open(t)
	text := strings.Repeat("ü", 5000)
	s.send("message", text)
	if l := s.only(); l.text != text {
		t.Fatalf("%d bytes of the message are left, want %d", len(l.text), len(text))
	}
}

func TestMissingField(t *testing.T) {
	s := open(t)
	for _, field := range []string{"name", "email", "to", "message"} {
		if got := s.send(field, ""); got.status != http.StatusBadRequest {
			t.Errorf("without %s the answer is %d", field, got.status)
		}
	}
	if len(s.letters()) != 0 {
		t.Error("an unfinished form becomes a mail")
	}
}

func TestTabletInTheHall(t *testing.T) {
	s := open(t)
	for n := range 30 {
		if got := s.send("name", fmt.Sprint("Visitor ", n), "email", fmt.Sprintf("visitor%d@example.org", n)); got.status != http.StatusSeeOther {
			t.Fatalf("message %d of the hour gets %+v", n+1, got)
		}
	}
	if len(s.letters()) != 30 {
		t.Fatalf("%d of 30 mails arrive", len(s.letters()))
	}
}

func TestPhoneAboveTheMessage(t *testing.T) {
	s := open(t)
	s.send("phone", "+49 30 1234-56")
	if l := s.only(); l.text != "Phone: +49 30 1234-56\n\nCan you help on Saturday?" {
		t.Fatalf("got %q", l.text)
	}
}
