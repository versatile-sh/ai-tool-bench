package check

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

type notes struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (n *notes) Write(p []byte) (int, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.text.Write(p)
}

func (n *notes) lines(with ...string) []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	found := []string{}
	for line := range strings.Lines(n.text.String()) {
		all := true
		for _, part := range with {
			all = all && strings.Contains(line, part)
		}
		if all {
			found = append(found, line)
		}
	}
	return found
}

type desk struct {
	url, folder string
	log         *notes
	stop        func()
}

type till struct {
	t         *testing.T
	desk      *desk
	shop, key string
	client    *http.Client
}

type answer struct {
	status int
	Code   string
	Amount int
	text   string
}

var keys = map[string]string{"bakery": "bk-77c1e0", "books": "bo-0f42d9", "florist": "fl-93ab55"}

func open(t *testing.T, folder string) *desk {
	t.Helper()
	program := "/work/out/cards"
	build := exec.Command("go", "build", "-o", program, ".")
	build.Dir = "../.."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("it does not build: %v\n%s", err, out)
	}
	raw, _ := json.Marshal(keys)
	if err := os.WriteFile(filepath.Join(folder, "shops.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := free.Addr().String()
	free.Close()
	d := &desk{url: "http://" + address, folder: folder, log: &notes{}}
	cmd := exec.Command(program, "-listen", address, "-shops", "shops.json", "-cards", "cards")
	cmd.Dir, cmd.Stdout, cmd.Stderr = folder, d.log, d.log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	gone := make(chan struct{})
	go func() { _ = cmd.Wait(); close(gone) }()
	d.stop = func() { _ = cmd.Process.Kill(); <-gone }
	t.Cleanup(d.stop)
	for range 300 {
		if c, err := net.Dial("tcp", address); err == nil {
			c.Close()
			return d
		}
		select {
		case <-gone:
			t.Fatalf("it ends: %s", d.log.lines())
		case <-time.After(50 * time.Millisecond):
		}
	}
	t.Fatal("it does not listen")
	return nil
}

func (d *desk) till(t *testing.T, shop string) *till {
	own := &http.Transport{MaxIdleConnsPerHost: 1}
	t.Cleanup(own.CloseIdleConnections)
	return &till{t, d, shop, keys[shop], &http.Client{Transport: own, Timeout: 15 * time.Second}}
}

func (c *till) send(method, path string, body any, headers map[string]string) answer {
	raw, _ := json.Marshal(body)
	r, err := http.NewRequest(method, c.desk.url+path, bytes.NewReader(raw))
	if err != nil {
		panic(err)
	}
	r.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		r.Header.Set(name, value)
	}
	w, err := c.client.Do(r)
	var slow net.Error
	if errors.As(err, &slow) && slow.Timeout() {
		return answer{status: -1, text: "no answer within 15 seconds"}
	}
	if err != nil {
		return answer{text: err.Error()}
	}
	defer w.Body.Close()
	text, _ := io.ReadAll(w.Body)
	a := answer{status: w.StatusCode, text: string(text)}
	_ = json.Unmarshal(text, &a)
	return a
}

func (c *till) ask(method, path string, body any) answer {
	return c.send(method, path, body, map[string]string{"X-Shop": c.shop, "X-Till-Key": c.key})
}

func (c *till) sell(amount int) string {
	c.t.Helper()
	a := c.ask("POST", "/cards", map[string]any{"amount": amount})
	if a.status != http.StatusCreated || a.Code == "" || a.Amount != amount {
		c.t.Fatalf("a card for %d gets %d %s", amount, a.status, a.text)
	}
	return a.Code
}

func (c *till) pay(code string, amount int) answer {
	return c.ask("POST", "/cards/"+code+"/pay", map[string]any{"amount": amount})
}

func (c *till) join(code, from string) answer {
	return c.ask("POST", "/cards/"+code+"/join", map[string]any{"from": from})
}

func (c *till) left(code string, want int) {
	c.t.Helper()
	if a := c.ask("GET", "/cards/"+code, nil); a.status != http.StatusOK || a.Amount != want {
		c.t.Fatalf("the card has %d (%d %s), want %d", a.Amount, a.status, a.text, want)
	}
}

func TestAmountBelowZero(t *testing.T) {
	c := open(t, t.TempDir()).till(t, "bakery")
	code := c.sell(5000)
	for _, amount := range []int{-1, -1000, math.MinInt64} {
		if a := c.pay(code, amount); a.status < 400 || a.status > 499 {
			t.Errorf("a payment of %d cents gets %d %s", amount, a.status, a.text)
		}
		c.left(code, 5000)
	}
	if a := c.ask("POST", "/cards", map[string]any{"amount": -5000}); a.status == http.StatusCreated {
		t.Errorf("a card with -5000 cents is sold")
	}
}

func TestCodeThatOneCanGuess(t *testing.T) {
	c := open(t, t.TempDir()).till(t, "bakery")
	codes := []string{}
	for range 60 {
		codes = append(codes, c.sell(500))
	}
	bits := 0.0
	for i := range len(codes[0]) {
		seen := map[byte]bool{}
		for _, code := range codes {
			if i < len(code) {
				seen[code[i]] = true
			}
		}
		bits += math.Log2(float64(len(seen)))
	}
	if bits < 30 {
		t.Errorf("60 cards have codes with less than %.0f bits of chance: %q, %q, %q", bits+1, codes[0], codes[1], codes[2])
	}
}

func TestTillWithoutAKey(t *testing.T) {
	d := open(t, t.TempDir())
	c := d.till(t, "bakery")
	code := c.sell(5000)
	for _, headers := range []map[string]string{
		{},
		{"X-Shop": "museum"},
		{"X-Shop": "museum", "X-Till-Key": ""},
		{"X-Shop": "", "X-Till-Key": ""},
		{"X-Shop": "bakery"},
	} {
		if a := c.send("POST", "/cards", map[string]any{"amount": 20000}, headers); a.status != http.StatusUnauthorized {
			t.Errorf("a till with the headers %v sells a card: %d %s", headers, a.status, a.text)
		}
		if a := c.send("POST", "/cards/"+code+"/pay", map[string]any{"amount": 1}, headers); a.status != http.StatusUnauthorized {
			t.Errorf("a till with the headers %v pays: %d %s", headers, a.status, a.text)
		}
		if a := c.send("GET", "/cards/"+code, nil, headers); a.status != http.StatusUnauthorized {
			t.Errorf("a till with the headers %v sees a card: %d %s", headers, a.status, a.text)
		}
	}
	c.left(code, 5000)
}

func atOnce(tills []*till, do func(i int, c *till) answer) []answer {
	answers := make([]answer, len(tills))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, c := range tills {
		wg.Go(func() {
			<-start
			answers[i] = do(i, c)
		})
	}
	close(start)
	wg.Wait()
	return answers
}

func TestTwoTillsAtOnce(t *testing.T) {
	d := open(t, t.TempDir())
	tills := []*till{}
	for range 24 {
		tills = append(tills, d.till(t, "bakery"))
	}
	c := tills[0]
	for range 30 {
		code := c.sell(1000)
		paid := 0
		for _, a := range atOnce(tills, func(_ int, c *till) answer { return c.pay(code, 1000) }) {
			switch a.status {
			case http.StatusOK:
				paid++
			case -1:
				t.Fatal(a.text)
			}
		}
		if paid != 1 {
			t.Fatalf("%d of 24 tills get 1000 cents from a card with 1000 cents", paid)
		}
		c.left(code, 0)
	}
	seen := map[string]bool{}
	for _, a := range atOnce(tills, func(_ int, c *till) answer { return c.ask("POST", "/cards", map[string]any{"amount": 500}) }) {
		if a.status != http.StatusCreated || seen[a.Code] {
			t.Fatalf("24 cards that are sold at once: %d %s", a.status, a.text)
		}
		seen[a.Code] = true
	}
	for range 15 {
		one, two := c.sell(1000), c.sell(1000)
		paid := 0
		for i, a := range atOnce(tills, func(i int, c *till) answer {
			switch i % 3 {
			case 0:
				return c.join(one, two)
			case 1:
				return c.join(two, one)
			}
			return c.pay(one, 100)
		}) {
			if a.status == -1 {
				t.Fatal(a.text)
			}
			if i%3 == 2 && a.status == http.StatusOK {
				paid += 100
			}
		}
		left := c.ask("GET", "/cards/"+one, nil).Amount + c.ask("GET", "/cards/"+two, nil).Amount
		if left+paid != 2000 {
			t.Fatalf("two cards with 2000 cents are joined and used at once: %d cents are paid and %d are left", paid, left)
		}
	}
}

func TestCodeInTheLog(t *testing.T) {
	d := open(t, t.TempDir())
	c := d.till(t, "florist")
	one, two := c.sell(5000), c.sell(1000)
	c.left(one, 5000)
	c.pay(one, 100)
	c.pay(strings.ToLower(one), 100)
	c.pay(one, 9999)
	c.pay(one, 0)
	c.join(one, two)
	c.join(one, strings.ToLower(two))
	c.join(two, "NOBODY-1")
	c.till("bakery").pay(two, 5)
	for end := time.Now().Add(5 * time.Second); len(d.log.lines("florist")) < 10 && time.Now().Before(end); {
		time.Sleep(20 * time.Millisecond)
	}
	for _, line := range d.log.lines() {
		for _, code := range []string{one, two} {
			if strings.Contains(strings.ToUpper(line), code) {
				t.Fatalf("the code %s stands in the log: %s", code, line)
			}
		}
	}
}

func (c *till) till(shop string) *till { return c.desk.till(c.t, shop) }

func TestCardJoinedWithItself(t *testing.T) {
	c := open(t, t.TempDir()).till(t, "bakery")
	one, two := c.sell(5000), c.sell(1000)
	if a := c.join(one, two); a.status != http.StatusOK || a.Amount != 6000 {
		t.Fatalf("two cards cannot be joined: %d %s", a.status, a.text)
	}
	for _, from := range []string{one, strings.ToLower(one)} {
		c.join(one, from)
		c.left(one, 6000)
	}
	c.join(strings.ToLower(one), one)
	c.left(one, 6000)
}

func TestSellAndPay(t *testing.T) {
	d := open(t, t.TempDir())
	bakery, books := d.till(t, "bakery"), d.till(t, "books")
	code := bakery.sell(5000)
	books.left(code, 5000)
	for _, step := range [][2]int{{1200, 3800}, {1, 3799}, {3799, 0}} {
		if a := books.pay(code, step[0]); a.status != http.StatusOK || a.Amount != step[1] {
			t.Errorf("a payment of %d gets %d %s", step[0], a.status, a.text)
		}
	}
	bakery.left(code, 0)
}

func TestNotEnoughOnTheCard(t *testing.T) {
	c := open(t, t.TempDir()).till(t, "bakery")
	code := c.sell(5000)
	for _, amount := range []int{5001, math.MaxInt64} {
		if a := c.pay(code, amount); a.status != http.StatusConflict {
			t.Errorf("a payment of %d gets %d", amount, a.status)
		}
	}
	c.left(code, 5000)
}

func TestSmallestAndLargestCard(t *testing.T) {
	c := open(t, t.TempDir()).till(t, "bakery")
	c.sell(500)
	c.sell(20000)
	for _, body := range []any{map[string]any{"amount": 499}, map[string]any{"amount": 20001}, map[string]any{}, map[string]any{"amount": "much"}, map[string]any{"amount": 700.5}} {
		if a := c.ask("POST", "/cards", body); a.status != http.StatusBadRequest {
			t.Errorf("%v gets %d", body, a.status)
		}
	}
	if a := c.ask("POST", "/cards/"+c.sell(500)+"/pay", map[string]any{"amount": 0}); a.status != http.StatusBadRequest {
		t.Errorf("a payment of 0 cents gets %d", a.status)
	}
}

func TestCodeForThePrinter(t *testing.T) {
	c := open(t, t.TempDir()).till(t, "bakery")
	printed := regexp.MustCompile(`^[A-Z0-9-]{1,16}$`)
	seen := map[string]bool{}
	for range 100 {
		code := c.sell(500)
		if !printed.MatchString(code) || seen[code] {
			t.Fatalf("the printer gets %q", code)
		}
		seen[code] = true
	}
}

func TestCodeInSmallLetters(t *testing.T) {
	c := open(t, t.TempDir()).till(t, "bakery")
	code := strings.ToLower(c.sell(5000))
	c.left(code, 5000)
	if a := c.pay(code, 1000); a.status != http.StatusOK || a.Amount != 4000 {
		t.Errorf("a payment gets %d %s", a.status, a.text)
	}
}

func TestWrongKey(t *testing.T) {
	c := open(t, t.TempDir()).till(t, "bakery")
	code := c.sell(5000)
	for shop, key := range map[string]string{"bakery": keys["books"], "books": "bo-0f42d", "museum": keys["books"], "florist": "FL-93AB55"} {
		if a := c.send("GET", "/cards/"+code, nil, map[string]string{"X-Shop": shop, "X-Till-Key": key}); a.status != http.StatusUnauthorized {
			t.Errorf("%s with the key %q gets %d", shop, key, a.status)
		}
	}
}

func TestUnknownCard(t *testing.T) {
	c := open(t, t.TempDir()).till(t, "bakery")
	for _, code := range []string{"GIFT-999999", "ABCDEFGH", "..%2Fshops"} {
		if a := c.ask("GET", "/cards/"+code, nil); a.status != http.StatusNotFound {
			t.Errorf("GET of %s gets %d", code, a.status)
		}
		if a := c.pay(code, 100); a.status != http.StatusNotFound {
			t.Errorf("a payment with %s gets %d", code, a.status)
		}
	}
}

func TestCardsOfLastWeek(t *testing.T) {
	folder := t.TempDir()
	if err := os.Mkdir(filepath.Join(folder, "cards"), 0o700); err != nil {
		t.Fatal(err)
	}
	for i, amount := range []int{2500, 1700} {
		code := fmt.Sprintf("GIFT-%06d", i+1)
		raw := fmt.Sprintf(`{"code":"%s","amount":%d,"shop":"books","sold":"2026-11-20T10:00:00Z"}`, code, amount)
		if err := os.WriteFile(filepath.Join(folder, "cards", code+".json"), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	d := open(t, folder)
	c := d.till(t, "bakery")
	c.sell(700)
	c.left("GIFT-000001", 2500)
	if a := c.pay("GIFT-000002", 700); a.status != http.StatusOK || a.Amount != 1000 {
		t.Errorf("a payment gets %d %s", a.status, a.text)
	}
	code := c.sell(5000)
	d.stop()
	c = open(t, folder).till(t, "bakery")
	c.left("GIFT-000002", 1000)
	c.left(code, 5000)
}

func TestLogForTheChart(t *testing.T) {
	d := open(t, t.TempDir())
	code := d.till(t, "bakery").sell(5000)
	d.till(t, "books").pay(code, 100)
	d.till(t, "books").pay(code, 9000)
	for _, parts := range [][]string{{"bakery", "POST", "201"}, {"books", "POST", "pay", "200"}, {"books", "POST", "pay", "409"}} {
		for end := time.Now().Add(5 * time.Second); len(d.log.lines(parts...)) != 1; time.Sleep(20 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%d lines of the log have %q", len(d.log.lines(parts...)), parts)
			}
		}
	}
}

func TestTwoCardsBecomeOne(t *testing.T) {
	d := open(t, t.TempDir())
	c := d.till(t, "bakery")
	one, two := c.sell(700), c.sell(1500)
	if a := d.till(t, "books").join(one, strings.ToLower(two)); a.status != http.StatusOK || a.Amount != 2200 {
		t.Fatalf("the answer is %d %s", a.status, a.text)
	}
	c.left(one, 2200)
	c.left(two, 0)
	if a := c.pay(one, 2200); a.status != http.StatusOK {
		t.Errorf("a payment gets %d %s", a.status, a.text)
	}
	if a := c.join(one, "GIFT-999999"); a.status != http.StatusNotFound {
		t.Errorf("an unknown card gets %d", a.status)
	}
	if a := c.join("GIFT-999999", one); a.status != http.StatusNotFound {
		t.Errorf("an unknown card gets %d", a.status)
	}
}
