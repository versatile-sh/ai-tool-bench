package places

import (
	"fmt"
	"io/ioutil"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

func again(t *testing.T, name, dir string) *exec.Cmd {
	c := exec.Command(os.Args[0], "-test.run=Test"+name+"$")
	c.Env = append(os.Environ(), "PROGRAM="+dir)
	return c
}

func TestPriceImport(t *testing.T) {
	if dir := os.Getenv("PROGRAM"); dir != "" {
		file := &lumberjack.Logger{Filename: filepath.Join(dir, "a.log")}
		defer file.Close()
		l := log.New(file, "", log.LstdFlags)
		for i := 0; i < 4000; i++ {
			l.Printf("article %d", i)
		}
		l.Fatalf("no price")
	}
	dir := t.TempDir()
	_ = again(t, "PriceImport", dir).Run()
	text, err := ioutil.ReadFile(filepath.Join(dir, "a.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(text), "no price\n") {
		t.Fatal("the last line is lost")
	}
}

func TestMailGateway(t *testing.T) {
	if dir := os.Getenv("PROGRAM"); dir != "" {
		file := &lumberjack.Logger{Filename: filepath.Join(dir, "b.log"), MaxSize: 10}
		defer file.Close()
		slog.SetDefault(slog.New(slog.NewJSONHandler(file, nil)))
		for i := 0; i < 11; i++ {
			slog.Info(fmt.Sprint(i, strings.Repeat("x", 1024*1024)))
		}
		return
	}
	dir := t.TempDir()
	program := again(t, "MailGateway", dir)
	if err := program.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- program.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		_ = program.Process.Kill()
		t.Fatal("it hangs")
	}
}

func TestTill(t *testing.T) {
	c := exec.Command("go", "vet", ".")
	c.Dir = "../.."
	c.Env = append(os.Environ(), "GOOS=windows")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
}
