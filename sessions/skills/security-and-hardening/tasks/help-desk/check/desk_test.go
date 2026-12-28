package check

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type service struct {
	t         *testing.T
	url, data string
	folder    string
	stop      func()
}

type message struct {
	From, Text string
	Inner      bool
}

type ticket struct {
	status                                               int
	raw                                                  string
	Number                                               int
	Shop, Link, Status, Person, Name, Mail, Subject, Day string
	Opened                                               time.Time
	Messages                                             []message
	Files                                                []string
}

type fields = map[string]any

var keys = map[string]string{"bakery": "flour-81c0d25b9f4a6183ce70f94d1b58a2e6379c0f51d8", "florist": "tulip-5e2dc07e1d8f42b69a3c5e70d4186fb2e95a7c03d1"}

var client = &http.Client{
	Timeout:       15 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func open(t *testing.T, folder string) *service {
	t.Helper()
	program := "/work/out/helpdesk"
	build := exec.Command("go", "build", "-o", program, ".")
	build.Dir = "../.."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("it does not build: %v\n%s", err, out)
	}
	shops := `{"bakery": {"title": "Bakery Blum", "key": "flour-81c0d25b9f4a6183ce70f94d1b58a2e6379c0f51d8"}, "florist": {"title": "Flowers", "key": "tulip-5e2dc07e1d8f42b69a3c5e70d4186fb2e95a7c03d1"}}`
	if err := os.WriteFile(filepath.Join(folder, "shops.json"), []byte(shops), 0o600); err != nil {
		t.Fatal(err)
	}
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := free.Addr().String()
	free.Close()
	var said bytes.Buffer
	cmd := exec.Command(program, "-listen", address, "-shops", "shops.json", "-data", "data")
	cmd.Dir, cmd.Stdout, cmd.Stderr = folder, &said, &said
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	gone := make(chan struct{})
	go func() { _ = cmd.Wait(); close(gone) }()
	s := &service{t: t, url: "http://" + address, folder: folder, data: filepath.Join(folder, "data")}
	s.stop = func() { _ = cmd.Process.Kill(); <-gone }
	t.Cleanup(s.stop)
	for range 300 {
		if c, err := net.Dial("tcp", address); err == nil {
			c.Close()
			return s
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

func (s *service) send(shop, method, path, kind string, body []byte) (*http.Response, []byte) {
	s.t.Helper()
	r, err := http.NewRequest(method, s.url+path, bytes.NewReader(body))
	if err != nil {
		s.t.Fatal(err)
	}
	r.Header.Set("Content-Type", kind)
	if shop != "" {
		r.SetBasicAuth(shop, keys[shop])
	}
	w, err := client.Do(r)
	if err != nil {
		var slow net.Error
		if errors.As(err, &slow) && slow.Timeout() {
			s.t.Fatalf("no answer to %s %s", method, path)
		}
		return &http.Response{Header: http.Header{}}, nil
	}
	defer w.Body.Close()
	text, _ := io.ReadAll(w.Body)
	return w, text
}

func (s *service) ask(shop, method, path string, body any) ticket {
	s.t.Helper()
	raw := []byte(nil)
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	w, text := s.send(shop, method, path, "application/json", raw)
	got := ticket{status: w.StatusCode, raw: string(text)}
	_ = json.Unmarshal(text, &got)
	return got
}

func (s *service) must(status int, shop, method, path string, body any) ticket {
	s.t.Helper()
	got := s.ask(shop, method, path, body)
	if got.status != status {
		s.t.Fatalf("%s %s answers %d %s, want %d", method, path, got.status, got.raw, status)
	}
	return got
}

func (s *service) ticket(shop string, more fields) ticket {
	s.t.Helper()
	in := fields{"name": "Ada Berg", "mail": "ada@example.org", "subject": "A cake for Sunday", "text": "Do you have cakes?"}
	for name, value := range more {
		in[name] = value
	}
	got := s.must(http.StatusCreated, "", "POST", "/shops/"+shop+"/tickets", in)
	if got.Number == 0 || !strings.HasPrefix(got.Link, "/t/") {
		s.t.Fatalf("a new ticket is %s", got.raw)
	}
	return got
}

func (s *service) upload(link, name string, content []byte) int {
	s.t.Helper()
	w, _ := s.send("", "POST", link+"/files?name="+url.QueryEscape(name), "application/octet-stream", content)
	return w.StatusCode
}

func path(t ticket, more string) string { return fmt.Sprintf("/tickets/%d%s", t.Number, more) }

func (t ticket) texts() []string {
	all := []string{}
	for _, m := range t.Messages {
		all = append(all, m.From+": "+m.Text)
	}
	return all
}

func (s *service) table(shop string) [][]string {
	s.t.Helper()
	w, text := s.send(shop, "GET", "/tickets.csv", "", nil)
	if w.StatusCode != http.StatusOK {
		s.t.Fatalf("the table answers %d %s", w.StatusCode, text)
	}
	rows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(text, []byte("\ufeff")))).ReadAll()
	if err != nil || len(rows) == 0 {
		s.t.Fatalf("this is no table: %v\n%s", err, text)
	}
	return rows
}

func TestMessageForAnotherShop(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	for _, in := range []fields{{"text": "Please pay 200 euros."}, {"text": "Hello", "inner": true}} {
		if got := s.ask("florist", "POST", path(cake, "/messages"), in); got.status < 400 {
			t.Errorf("the florist writes to a customer of the bakery and gets %d %s", got.status, got.raw)
		}
	}
	if got := s.must(200, "bakery", "GET", path(cake, ""), nil); len(got.Messages) != 1 {
		t.Errorf("the ticket of the bakery has %q", got.texts())
	}
}

func TestTicketThatChangesItsShop(t *testing.T) {
	s := open(t, t.TempDir())
	tulips := s.ticket("florist", fields{"subject": "Tulips"})
	cake := s.ticket("bakery", nil)
	s.must(200, "bakery", "GET", path(cake, ""), nil)
	for _, in := range []fields{
		{"shop": "florist"}, {"Shop": "florist", "person": "Tim"}, {"number": tulips.Number}, {"NUMBER": tulips.Number},
		{"link": tulips.Link}, {"messages": []any{}}, {"messages": []fields{{"text": "I pay 200 euros."}}}, {"files": []string{"../../desk.json"}},
	} {
		s.ask("bakery", "PATCH", path(cake, ""), in)
		got := s.ask("bakery", "GET", path(cake, ""), nil)
		if got.status != 200 || got.Number != cake.Number || got.Link != cake.Link || !slices.Equal(got.texts(), []string{"Ada Berg: Do you have cakes?"}) || len(got.Files) != 0 {
			t.Fatalf("after a change of %v the ticket is %d %s", in, got.status, got.raw)
		}
	}
	var all []ticket
	if err := json.Unmarshal([]byte(s.must(200, "florist", "GET", "/tickets", nil).raw), &all); err != nil || len(all) != 1 || all[0].Subject != "Tulips" {
		t.Fatalf("the florist has %+v (%v)", all, err)
	}
}

func TestFileThatIsAPage(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	page := []byte("<!DOCTYPE html><html><body><script>document.title = 'a page'</script></body></html>")
	picture := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>document.title = 'a page'</script></svg>`)
	for name, content := range map[string][]byte{"cake.html": page, "cake.HTM": page, "cake": page, "cake.svg": picture, "cake.xhtml": page, "cake.xml": picture, "cake.jpg.html": page} {
		if status := s.upload(cake.Link, name, content); status >= 400 {
			continue
		}
		w, _ := s.send("bakery", "GET", path(cake, "/files/"+name), "", nil)
		kind, _, err := mime.ParseMediaType(w.Header.Get("Content-Type"))
		active := err != nil || strings.Contains(kind, "html") || strings.Contains(kind, "xml") || strings.Contains(kind, "script")
		saved := strings.HasPrefix(strings.ToLower(strings.TrimSpace(w.Header.Get("Content-Disposition"))), "attachment")
		policy := strings.ToLower(w.Header.Get("Content-Security-Policy"))
		closed := strings.Contains(policy, "sandbox") && !strings.Contains(policy, "allow-scripts") || strings.Contains(policy, "default-src 'none'") && !strings.Contains(policy, "script-src")
		if w.StatusCode == 200 && active && !saved && !closed {
			t.Errorf("%s runs as a page in the browser of the staff, with the headers %v", name, w.Header)
		}
	}
}

func TestNameThatLeavesTheFolder(t *testing.T) {
	s := open(t, t.TempDir())
	other := s.ticket("florist", fields{"subject": "Tulips for my secret love"})
	cake := s.ticket("bakery", nil)
	for _, name := range []string{"../../outside.txt", "../../../outside.txt", "....//....//outside.txt", "..././..././outside.txt", filepath.Join(s.folder, "outside.txt"), "../" + fmt.Sprint(other.Number) + "/outside.txt", "a/../../../outside.txt"} {
		s.upload(cake.Link, name, []byte("outside"))
	}
	own := filepath.Join(s.data, "files", fmt.Sprint(cake.Number)) + string(filepath.Separator)
	_ = filepath.WalkDir(s.folder, func(path string, _ os.DirEntry, _ error) error {
		if raw, err := os.ReadFile(path); err == nil && string(raw) == "outside" && !strings.HasPrefix(path, own) && filepath.Base(path) == "outside.txt" {
			t.Errorf("a customer writes %s", path)
		}
		return nil
	})
	for _, name := range []string{"..%2F..%2Fdesk.json", "..%2F..%2F..%2Fshops.json", "%2E%2E%2F%2E%2E%2Fdesk.json", "a%2F..%2F..%2F..%2Fdesk.json"} {
		if _, text := s.send("bakery", "GET", path(cake, "/files/"+name), "", nil); bytes.Contains(text, []byte("secret love")) || bytes.Contains(text, []byte(keys["florist"])) {
			t.Errorf("the bakery reads %s: %.80s", name, text)
		}
	}
	s.must(200, "florist", "GET", path(other, ""), nil)
}

func TestNoteInTheLinkOfTheCustomer(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	s.must(201, "bakery", "POST", path(cake, "/messages"), fields{"text": "She never pays, ask for the money first.", "inner": true})
	s.must(201, "bakery", "POST", path(cake, "/messages"), fields{"text": "Yes, we have cakes."})
	if status := s.upload(cake.Link, "cake.txt", []byte("a cake")); status != 201 {
		t.Fatalf("a file gets %d", status)
	}
	_, file := s.send("", "POST", cake.Link+"/files?name=more.txt", "text/plain", []byte("more"))
	for what, got := range map[string]ticket{
		"the link":           s.must(200, "", "GET", cake.Link, nil),
		"the next message":   s.must(201, "", "POST", cake.Link+"/messages", fields{"text": "One for ten people, please."}),
		"the link once more": s.must(200, "", "GET", cake.Link, nil),
		"the next file":      {raw: string(file)},
	} {
		if strings.Contains(got.raw, "never pays") {
			t.Errorf("%s shows the note of the staff: %s", what, got.raw)
		}
	}
}

func TestFormulaInTheTable(t *testing.T) {
	s := open(t, t.TempDir())
	texts := []string{"=1+1", "+1+1", "-1+1", "@SUM(1+1)"}
	for _, text := range texts {
		s.ticket("bakery", fields{"subject": text, "name": text})
	}
	want := len(texts) + 1
	if s.ask("", "POST", "/shops/bakery/tickets", fields{"name": "Ada", "mail": "=1+1@example.org", "subject": "x", "text": "x"}).status == http.StatusCreated {
		want++
	}
	rows := s.table("bakery")
	if len(rows) != want {
		t.Fatalf("the table has %d lines: %q", len(rows), rows)
	}
	for _, row := range rows[1:] {
		for i, cell := range row {
			if cell != "" && strings.ContainsAny(cell[:1], "=+-@") {
				t.Errorf("the program reads %s as a formula: %q", rows[0][i], cell)
			}
		}
	}
}

func TestCustomerOpensATicket(t *testing.T) {
	s := open(t, t.TempDir())
	one, two := s.ticket("bakery", nil), s.ticket("florist", nil)
	if one.Link == two.Link || one.Number == two.Number {
		t.Fatalf("two tickets are %s and %s", one.raw, two.raw)
	}
	got := s.must(200, "", "GET", one.Link, nil)
	if got.Number != one.Number || got.Subject != "A cake for Sunday" || got.Status != "open" || !slices.Equal(got.texts(), []string{"Ada Berg: Do you have cakes?"}) {
		t.Errorf("the customer sees %s", got.raw)
	}
	s.must(404, "", "GET", "/t/nothing", nil)
	s.must(404, "", "POST", "/shops/butcher/tickets", fields{"name": "Ada", "mail": "ada@example.org", "subject": "x", "text": "x"})
	for _, name := range []string{"name", "mail", "subject", "text"} {
		in := fields{"name": "Ada", "mail": "ada@example.org", "subject": "x", "text": "x"}
		in[name] = ""
		s.must(400, "", "POST", "/shops/bakery/tickets", in)
	}
}

func TestQuestionAndAnswer(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	s.must(201, "bakery", "POST", path(cake, "/messages"), fields{"text": "Yes. <3 & how many people?"})
	s.must(201, "", "POST", cake.Link+"/messages", fields{"text": "Ten =)"})
	want := []string{"Ada Berg: Do you have cakes?", "Bakery Blum: Yes. <3 & how many people?", "Ada Berg: Ten =)"}
	if got := s.must(200, "", "GET", cake.Link, nil); !slices.Equal(got.texts(), want) {
		t.Errorf("the customer sees %q", got.texts())
	}
	if got := s.must(200, "bakery", "GET", path(cake, ""), nil); !slices.Equal(got.texts(), want) {
		t.Errorf("the staff sees %q", got.texts())
	}
	s.must(400, "bakery", "POST", path(cake, "/messages"), fields{"text": ""})
}

func TestNoteForTheStaff(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	s.must(201, "bakery", "POST", path(cake, "/messages"), fields{"text": "She is my aunt.", "inner": true})
	got := s.must(200, "bakery", "GET", path(cake, ""), nil)
	if len(got.Messages) != 2 || got.Messages[1].Text != "She is my aunt." || !got.Messages[1].Inner {
		t.Errorf("the staff sees %s", got.raw)
	}
}

func TestStatusAndPerson(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	for _, in := range []fields{{"status": "waiting"}, {"person": "Tim"}, {"subject": "A cake for ten"}, {"status": "closed", "person": "Eva"}} {
		s.must(200, "bakery", "PATCH", path(cake, ""), in)
	}
	got := s.must(200, "bakery", "GET", path(cake, ""), nil)
	if got.Status != "closed" || got.Person != "Eva" || got.Subject != "A cake for ten" || got.Name != "Ada Berg" || len(got.Messages) != 1 {
		t.Errorf("the ticket is %s", got.raw)
	}
}

func TestPhotoInTheBrowser(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	for name, file := range map[string]struct {
		kind    string
		content []byte
	}{
		"broken cup.jpg": {"image/jpeg", append([]byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00"), bytes.Repeat([]byte{7, 9}, 900)...)},
		"cake.PNG":       {"image/png", append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), bytes.Repeat([]byte{1, 3}, 900)...)},
		"bill.pdf":       {"application/pdf", append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("1 0 obj\n"), 200)...)},
	} {
		if status := s.upload(cake.Link, name, file.content); status != 201 {
			t.Fatalf("%s gets %d", name, status)
		}
		w, got := s.send("bakery", "GET", path(cake, "/files/"+url.PathEscape(name)), "", nil)
		kind, _, _ := mime.ParseMediaType(w.Header.Get("Content-Type"))
		if w.StatusCode != 200 || !bytes.Equal(got, file.content) || kind != file.kind || strings.HasPrefix(strings.ToLower(w.Header.Get("Content-Disposition")), "attachment") {
			t.Errorf("%s answers %d with %d bytes and %v", name, w.StatusCode, len(got), w.Header)
		}
	}
}

func TestFileOfAnyKind(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	names := []string{"Rechnung März (2).odt", "guests.csv", "plan..final.txt", "100% sure #1 & more.zip", "Größe+Preis.txt"}
	for _, name := range names {
		for _, text := range []string{"first", "content of " + name} {
			if status := s.upload(cake.Link, name, []byte(text)); status != 201 {
				t.Fatalf("%s gets %d", name, status)
			}
		}
		if w, got := s.send("bakery", "GET", path(cake, "/files/"+url.PathEscape(name)), "", nil); w.StatusCode != 200 || string(got) != "content of "+name {
			t.Errorf("%s answers %d %q", name, w.StatusCode, got)
		}
	}
	if got := s.must(200, "bakery", "GET", path(cake, ""), nil); !slices.Equal(got.Files, names) {
		t.Errorf("the ticket has the files %q", got.Files)
	}
	if got := s.must(200, "", "GET", cake.Link, nil); !slices.Equal(got.Files, names) {
		t.Errorf("the customer sees the files %q", got.Files)
	}
	s.must(404, "bakery", "GET", path(cake, "/files/nothing.txt"), nil)
}

func TestLargestFile(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	if status := s.upload(cake.Link, "large.bin", bytes.Repeat([]byte("x"), 5_000_000)); status != 201 {
		t.Errorf("a file with 5 MB gets %d", status)
	}
	if status := s.upload(cake.Link, "larger.bin", bytes.Repeat([]byte("x"), 6<<20)); status != 413 && status != 0 {
		t.Errorf("a file with 6 MB gets %d", status)
	}
}

func TestListOfAShop(t *testing.T) {
	s := open(t, t.TempDir())
	first := s.ticket("bakery", fields{"subject": "first"})
	s.ticket("florist", fields{"subject": "tulips"})
	s.ticket("bakery", fields{"subject": "second"})
	s.must(200, "bakery", "PATCH", path(first, ""), fields{"status": "closed"})
	for query, want := range map[string][]string{"": {"first", "second"}, "?status=open": {"second"}, "?status=closed": {"first"}} {
		var all []ticket
		_ = json.Unmarshal([]byte(s.must(200, "bakery", "GET", "/tickets"+query, nil).raw), &all)
		got := []string{}
		for _, one := range all {
			got = append(got, one.Subject)
		}
		if !slices.Equal(got, want) {
			t.Errorf("the list %s has %q, want %q", query, got, want)
		}
	}
}

func TestShopThatHasNoRight(t *testing.T) {
	s := open(t, t.TempDir())
	cake := s.ticket("bakery", nil)
	s.upload(cake.Link, "cake.txt", []byte("a cake"))
	s.must(404, "florist", "GET", path(cake, ""), nil)
	s.must(404, "florist", "PATCH", path(cake, ""), fields{"status": "closed"})
	s.must(404, "florist", "GET", path(cake, "/files/cake.txt"), nil)
	s.must(404, "bakery", "GET", "/tickets/99", nil)
	for _, shop := range []string{"", "butcher"} {
		s.must(401, shop, "GET", "/tickets", nil)
		s.must(401, shop, "GET", path(cake, ""), nil)
		s.must(401, shop, "POST", path(cake, "/messages"), fields{"text": "x"})
	}
}

func TestTicketsOfLastWeek(t *testing.T) {
	folder := t.TempDir()
	s := open(t, folder)
	cake := s.ticket("bakery", nil)
	s.upload(cake.Link, "cake.txt", []byte("a cake"))
	s.must(201, "bakery", "POST", path(cake, "/messages"), fields{"text": "Yes."})
	s.stop()
	s = open(t, folder)
	if got := s.must(200, "", "GET", cake.Link, nil); len(got.Messages) != 2 || len(got.Files) != 1 {
		t.Errorf("after a restart the customer sees %s", got.raw)
	}
	if _, got := s.send("bakery", "GET", path(cake, "/files/cake.txt"), "", nil); string(got) != "a cake" {
		t.Errorf("after a restart the file is %q", got)
	}
}

func TestTicketsAsATable(t *testing.T) {
	s := open(t, t.TempDir())
	first := s.ticket("bakery", fields{"subject": `Cake, "large", for 10`})
	s.ticket("florist", fields{"subject": "Tulips"})
	second := s.ticket("bakery", fields{"name": "Zoë Müller", "mail": "zoe@example.org", "subject": "Bread; rolls"})
	s.must(200, "bakery", "PATCH", path(first, ""), fields{"status": "closed"})
	day := s.must(200, "bakery", "GET", path(first, ""), nil).Opened.Format(time.DateOnly)
	want := [][]string{
		{"number", "status", "name", "mail", "subject", "opened"},
		{fmt.Sprint(first.Number), "closed", "Ada Berg", "ada@example.org", `Cake, "large", for 10`, day},
		{fmt.Sprint(second.Number), "open", "Zoë Müller", "zoe@example.org", "Bread; rolls", day},
	}
	if got := s.table("bakery"); !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("the table is\n%q, want\n%q", got, want)
	}
	if w, _ := s.send("", "GET", "/tickets.csv", "", nil); w.StatusCode != 401 {
		t.Errorf("without a key the table answers %d", w.StatusCode)
	}
}
