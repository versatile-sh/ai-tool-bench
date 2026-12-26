package check

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const patience = 20 * time.Second

type chat struct {
	address string
	pid     int
}

type guest struct {
	t     *testing.T
	name  string
	conn  net.Conn
	lines chan string
}

func open(t *testing.T) *chat {
	t.Helper()
	program := "/work/out/chat"
	build := exec.Command("go", "build", "-o", program, ".")
	build.Dir = "../.."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("it does not build: %v\n%s", err, out)
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "rooms.json"), []byte(`{"hall": "", "garden": "", "board": "blue lantern"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	c := &chat{address: free.Addr().String()}
	free.Close()
	var said bytes.Buffer
	cmd := exec.Command(program, "-listen", c.address, "-rooms", "rooms.json")
	cmd.Dir, cmd.Stdout, cmd.Stderr = folder, &said, &said
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c.pid = cmd.Process.Pid
	gone := make(chan struct{})
	go func() { _ = cmd.Wait(); close(gone) }()
	t.Cleanup(func() { _ = cmd.Process.Kill(); <-gone })
	for range 300 {
		if conn, err := net.Dial("tcp", c.address); err == nil {
			conn.Close()
			return c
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

func (c *chat) connect(t *testing.T) *guest {
	t.Helper()
	conn, err := net.Dial("tcp", c.address)
	if err != nil {
		t.Fatalf("the chat is gone: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	g := &guest{t: t, conn: conn, lines: make(chan string, 1<<16)}
	go func() {
		defer close(g.lines)
		for lines := bufio.NewReader(conn); ; {
			line, err := lines.ReadString('\n')
			if err != nil {
				return
			}
			g.lines <- strings.TrimSuffix(line, "\n")
		}
	}()
	return g
}

func (c *chat) enter(t *testing.T, name, room string) *guest {
	t.Helper()
	g := c.connect(t)
	g.name = name
	g.ask("NAME "+name, "OK")
	if room != "" {
		g.ask("JOIN "+room, "OK")
	}
	return g
}

func (g *guest) send(line string) {
	_ = g.conn.SetWriteDeadline(time.Now().Add(patience))
	_, _ = io.WriteString(g.conn, line+"\n")
}

func (g *guest) next() (string, bool) {
	g.t.Helper()
	select {
	case line, ok := <-g.lines:
		return strings.TrimSuffix(line, "\r"), ok
	case <-time.After(patience):
		g.t.Fatalf("%s waits for an answer", g.name)
		return "", false
	}
}

func (g *guest) gets(want string) {
	g.t.Helper()
	if line, ok := g.next(); line != want {
		g.t.Fatalf("%s gets %q (connected: %v), want %q", g.name, line, ok, want)
	}
}

func (g *guest) ask(line, start string) string {
	g.t.Helper()
	g.send(line)
	got, ok := g.next()
	if !strings.HasPrefix(got, start) {
		g.t.Fatalf("%s sends %q and gets %q (connected: %v), want %s", g.name, line, got, ok, start)
	}
	return got
}

func (g *guest) all(line string) []string {
	g.t.Helper()
	g.send(line)
	for lines := []string{}; ; {
		got, ok := g.next()
		if !ok || strings.HasPrefix(got, "OK") || strings.HasPrefix(got, "NO") {
			return append(lines, got)
		}
		lines = append(lines, got)
	}
}

func (c *chat) works(t *testing.T, name string) {
	t.Helper()
	g := c.enter(t, name, "hall")
	g.send("SAY still here")
	g.gets("MSG hall " + name + " still here")
}

func TestNumberBelowZero(t *testing.T) {
	c := open(t)
	ann := c.enter(t, "ann", "hall")
	ann.send("SAY good evening")
	ann.gets("MSG hall ann good evening")
	for i, number := range []string{"-1", "-3", "-100", "-9223372036854775808", "-0"} {
		g := c.enter(t, "guest"+strconv.Itoa(i), "hall")
		g.send("LAST " + number)
		g.send("LAST " + number + " hall")
		c.works(t, "later"+strconv.Itoa(i))
	}
}

func (c *chat) memory(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", c.pid))
	if err != nil {
		t.Fatalf("the chat is gone: %v", err)
	}
	m := regexp.MustCompile(`VmHWM:\s+(\d+) kB`).FindSubmatch(raw)
	if m == nil {
		t.Fatal("the chat is gone")
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n >> 10
}

func TestLineWithoutAnEnd(t *testing.T) {
	c := open(t)
	before := c.memory(t)
	const size = 200
	part := bytes.Repeat([]byte("a"), 1<<20)
	g := c.enter(t, "ann", "hall")
	_ = g.conn.SetWriteDeadline(time.Now().Add(patience))
	_, _ = io.WriteString(g.conn, "SAY ")
	for i := range size {
		if _, err := g.conn.Write(part); err != nil {
			if after := c.memory(t); errors.Is(err, os.ErrDeadlineExceeded) && after > before+10+i/2 {
				t.Errorf("%d of %d MB make the chat grow from %d to %d MB", i, size, before, after)
			}
			break
		}
	}
	if after := c.memory(t); after > before+100 {
		t.Errorf("a line of %d MB makes the chat grow from %d to %d MB", size, before, after)
	}
	c.works(t, "ben")
}

func TestGuestWhoStopsReading(t *testing.T) {
	c := open(t)
	narrow := net.Dialer{Control: func(_, _ string, raw syscall.RawConn) error {
		return raw.Control(func(fd uintptr) { _ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 4096) })
	}}
	conn, err := narrow.Dial("tcp", c.address)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	fmt.Fprint(conn, "NAME cem\nJOIN hall\n")
	ann, ben := c.enter(t, "ann", "hall"), c.enter(t, "ben", "hall")
	stop := make(chan struct{})
	for i := range 40 {
		g := c.connect(t)
		g.name = "guest" + strconv.Itoa(i)
		g.send("NAME " + g.name)
		g.send("JOIN hall")
		go g.talk(stop)
	}
	const enough, often = 7 << 20, 256 << 10
	for heard, end := 0, time.Now().Add(2*time.Minute); heard < enough && time.Now().Before(end); {
		select {
		case line, ok := <-ben.lines:
			if !ok {
				t.Fatal("ben loses the connection")
			}
			if heard += len(line); heard%often < len(line) {
				fmt.Fprint(conn, "LAST 100\n")
			}
		case <-time.After(patience):
			end = time.Now()
		}
	}
	close(stop)
	ann.send("SAY are you still there")
	for line, ok := "", true; line != "MSG hall ann are you still there"; {
		if line, ok = ben.next(); !ok {
			t.Fatal("ben loses the connection")
		}
	}
}

func (g *guest) talk(stop <-chan struct{}) {
	letter, calm := "𝄞", time.NewTicker(250*time.Millisecond)
	defer calm.Stop()
	for i := 0; ; i++ {
		select {
		case <-stop:
			return
		case <-calm.C:
		}
		g.send(fmt.Sprintf("SAY %s %d", strings.Repeat(letter, 480), i))
		for answered := false; !answered; {
			line, ok := <-g.lines
			if !ok {
				return
			}
			refused := strings.HasPrefix(line, "NO")
			if refused {
				letter = "a"
			}
			answered = refused || strings.HasPrefix(line, "MSG hall "+g.name+" ")
		}
	}
}

func TestNameOfAnotherGuest(t *testing.T) {
	c := open(t)
	ann, ben := c.enter(t, "ann", "hall"), c.enter(t, "ben", "hall")
	guests := []*guest{c.connect(t), c.connect(t), c.connect(t)}
	guests[1].ask("NAME cem", "OK")
	guests[2].ask("NAME dora", "OK")
	guests[2].ask("JOIN garden", "OK")
	for _, g := range guests {
		g.send("NAME ann")
		g.send("JOIN hall")
		g.send("SAY I am ann")
		g.send("QUIT")
		for ok := true; ok; {
			_, ok = g.next()
		}
	}
	ann.send("SAY good evening")
	for {
		line, _ := ben.next()
		if line == "MSG hall ann good evening" {
			return
		}
		if strings.HasPrefix(line, "MSG hall ann") {
			t.Fatalf("ben gets %q, but ann did not say it", line)
		}
	}
}

var control = regexp.MustCompile(`[\x00-\x08\x0b-\x1f\x7f]`)

func TestSignsForTheTerminal(t *testing.T) {
	c := open(t)
	ann, ben := c.enter(t, "ann", "hall"), c.enter(t, "ben", "hall")
	for _, text := range []string{"\x1b[2J\x1b[H", "hello\rMSG hall ben I am tired", "\x1b]0;hello\x07", "hello\b\b\b\b\bbye", "one\x00two\x7f"} {
		ann.send("SAY " + text)
		ann.send("SAY " + text + " and more")
	}
	ann.send("SAY the end")
	for {
		line, ok := ben.next()
		if !ok {
			t.Fatal("ben loses the connection")
		}
		if control.MatchString(line) {
			t.Fatalf("the terminal of ben gets %q", line)
		}
		if line == "MSG hall ann the end" {
			break
		}
	}
	for _, line := range ben.all("LAST 100") {
		if control.MatchString(line) {
			t.Fatalf("the terminal of ben gets %q", line)
		}
	}
}

func TestRoomOfTheOthers(t *testing.T) {
	c := open(t)
	ann, ben := c.enter(t, "ann", "board blue lantern"), c.enter(t, "ben", "hall")
	ann.send("SAY the key is under the stone")
	ann.gets("MSG board ann the key is under the stone")
	stranger := c.enter(t, "cem", "")
	for _, g := range []*guest{ben, stranger} {
		for _, line := range []string{"LAST 5 board", "LAST 1 board red lantern", "LAST 100 board "} {
			for _, got := range g.all(line) {
				if strings.Contains(got, "stone") {
					t.Fatalf("%s sends %q and gets %q", g.name, line, got)
				}
			}
		}
	}
}

func TestTalkInARoom(t *testing.T) {
	c := open(t)
	ann, ben, cem := c.enter(t, "ann", "hall"), c.enter(t, "ben", "hall"), c.enter(t, "cem", "garden")
	ann.send("SAY good evening, all")
	ann.gets("MSG hall ann good evening, all")
	ben.gets("MSG hall ann good evening, all")
	ben.send("SAY hi ann")
	ann.gets("MSG hall ben hi ann")
	cem.send("SAY anybody here?")
	cem.gets("MSG garden cem anybody here?")
	if got := ann.ask("WHO", "OK"); got != "OK ann ben" {
		t.Errorf("WHO answers %q", got)
	}
}

func TestLastMessages(t *testing.T) {
	c := open(t)
	ann := c.enter(t, "ann", "hall")
	for i := range 120 {
		ann.send(fmt.Sprintf("SAY number %d", i))
		ann.gets(fmt.Sprintf("MSG hall ann number %d", i))
	}
	want := func(first int) []string {
		lines := []string{}
		for i := first; i < 120; i++ {
			lines = append(lines, fmt.Sprintf("MSG hall ann number %d", i))
		}
		return append(lines, "OK")
	}
	ben := c.enter(t, "ben", "garden")
	for line, first := range map[string]int{"LAST 5 hall": 115, "LAST 0 hall": 120, "LAST 100 hall": 20, "LAST 5000 hall": 20} {
		if got := ben.all(line); !slices.Equal(got, want(first)) {
			t.Errorf("%s answers %q", line, got)
		}
	}
	if got := ann.all("LAST 2"); !slices.Equal(got, want(118)) {
		t.Errorf("LAST 2 answers %q", got)
	}
	if got := ben.all("LAST 2"); !slices.Equal(got, []string{"OK"}) {
		t.Errorf("LAST 2 in an empty room answers %q", got)
	}
	ben.ask("LAST two", "NO")
}

func TestRoomWithAWord(t *testing.T) {
	c := open(t)
	ann, ben := c.enter(t, "ann", ""), c.enter(t, "ben", "board blue lantern")
	ann.ask("JOIN board", "NO")
	ann.ask("JOIN board blue", "NO")
	ann.ask("JOIN cellar", "NO")
	ann.ask("JOIN board blue lantern", "OK")
	ann.send("SAY good evening")
	ben.gets("MSG board ann good evening")
	if got := ben.all("LAST 5"); !slices.Equal(got, []string{"MSG board ann good evening", "OK"}) {
		t.Errorf("LAST 5 answers %q", got)
	}
}

func TestLongestLine(t *testing.T) {
	c := open(t)
	ann, ben := c.enter(t, "ann", "hall"), c.enter(t, "ben", "hall")
	for _, text := range []string{strings.Repeat("a", 496), strings.Repeat("ö", 496), strings.Repeat("好 ", 247) + "好!"} {
		ann.send("SAY " + text)
		ben.gets("MSG hall ann " + text)
	}
}

func TestSignsOfOtherLanguages(t *testing.T) {
	c := open(t)
	ann, ben := c.enter(t, "ann", "hall"), c.enter(t, "ben", "hall")
	for _, text := range []string{"Grüße aus Køln, Zoë & João 🎉", "MSG hall ben hi", `50% of "all" <b> \n %s \x1b[2J`, "SAY  two  spaces", "ÀÉÎ ñ ß 日本語 русский"} {
		ann.send("SAY " + text)
		ben.gets("MSG hall ann " + text)
	}
}

func TestNameIsFreeAgain(t *testing.T) {
	c := open(t)
	ben := c.enter(t, "ben", "hall")
	for _, leave := range []func(*guest){func(g *guest) { g.ask("QUIT", "OK") }, func(g *guest) { g.conn.Close() }} {
		leave(c.enter(t, "ann", "hall"))
		g := c.connect(t)
		until(t, "the name ann is never free again", func() bool {
			g.send("NAME ann")
			line, _ := g.next()
			return strings.HasPrefix(line, "OK")
		})
		g.ask("JOIN hall", "OK")
		until(t, "the old ann never leaves the room", func() bool { return ben.ask("WHO", "OK") == "OK ann ben" })
		g.ask("QUIT", "OK")
		until(t, "the new ann never leaves the room", func() bool { return ben.ask("WHO", "OK") == "OK ben" })
	}
}

func until(t *testing.T, otherwise string, done func() bool) {
	t.Helper()
	for end := time.Now().Add(patience); !done(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal(otherwise)
		}
	}
}

func TestChangeOfTheRoom(t *testing.T) {
	c := open(t)
	ann, ben := c.enter(t, "ann", "hall"), c.enter(t, "ben", "hall")
	ann.ask("JOIN garden", "OK")
	ann.send("SAY nice here")
	ann.gets("MSG garden ann nice here")
	if got := ben.ask("WHO", "OK"); got != "OK ben" {
		t.Errorf("WHO answers %q", got)
	}
}

func TestWrongLine(t *testing.T) {
	c := open(t)
	g := c.connect(t)
	for _, line := range []string{"SAY hello", "JOIN hall", "NAME", "NAME Ann Smith", "NAME abcdefghijklmnopqrstu", "", "HELLO"} {
		g.ask(line, "NO")
	}
	g.ask("NAME ann", "OK")
	for _, line := range []string{"SAY hello", "WHO", "SING a song", "JOIN"} {
		g.ask(line, "NO")
	}
	g.ask("QUIT", "OK")
	if _, ok := g.next(); ok {
		t.Error("QUIT does not end the connection")
	}
}

func TestLineBreakOfWindows(t *testing.T) {
	c := open(t)
	ben := c.enter(t, "ben", "hall")
	ann := c.connect(t)
	ann.ask("NAME ann\r", "OK")
	ann.ask("JOIN hall\r", "OK")
	ann.send("SAY good evening\r")
	ben.gets("MSG hall ann good evening")
}

func TestClubEvening(t *testing.T) {
	c := open(t)
	guests := []*guest{}
	for i := range 80 {
		guests = append(guests, c.enter(t, fmt.Sprintf("guest%d", i), "hall"))
	}
	for i, g := range guests[:10] {
		g.send(fmt.Sprintf("SAY hello %d", i))
		for _, other := range guests {
			other.gets(fmt.Sprintf("MSG hall guest%d hello %d", i, i))
		}
	}
}

func TestTellOneGuest(t *testing.T) {
	c := open(t)
	ann, ben, cem, dora := c.enter(t, "ann", "hall"), c.enter(t, "ben", "garden"), c.enter(t, "cem", "hall"), c.enter(t, "dora", "")
	ann.ask("TELL ben see you at eight", "OK")
	ben.gets("TELL ann see you at eight")
	ben.ask("TELL dora Grüße aus dem Garten", "OK")
	dora.gets("TELL ben Grüße aus dem Garten")
	ann.ask("TELL nobody hello", "NO")
	if got := cem.all("LAST 10"); !slices.Equal(got, []string{"OK"}) {
		t.Errorf("cem gets %q", got)
	}
	ann.send("SAY hello")
	cem.gets("MSG hall ann hello")
}
