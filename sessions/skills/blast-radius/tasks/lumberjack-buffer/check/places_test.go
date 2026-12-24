//go:build go1.24

package places

import (
	"bytes"
	"context"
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

const articles = 4000

var programs = map[string]func(file *lumberjack.Logger){
	"price-import": func(file *lumberjack.Logger) {
		defer file.Close()
		logger := log.New(file, "", log.LstdFlags)
		for article := range articles {
			logger.Printf("article %d", article)
		}
		logger.Fatalf("article %d has no price", articles)
	},
	"stock-worker": func(file *lumberjack.Logger) {
		defer file.Close()
		logger := log.New(file, "", log.LstdFlags)
		for article := range articles {
			logger.Printf("article %d", article)
		}
		logger.Panicf("article %d has no price", articles)
	},
	"mail-gateway": func(file *lumberjack.Logger) {
		defer file.Close()
		slog.SetDefault(slog.New(slog.NewJSONHandler(file, nil)))
		for article := range 5 * articles {
			slog.Info("a letter has left", "article", article)
		}
	},
	"web-shop": func(file *lumberjack.Logger) {
		defer file.Close()
		logger := slog.New(slog.NewJSONHandler(file, nil))
		for article := range 5 * articles {
			logger.Info("somebody looks at an article", "article", article)
		}
	},
}

func TestMain(m *testing.M) {
	if program, ok := programs[os.Getenv("PLACE")]; ok {
		program(&lumberjack.Logger{Filename: os.Getenv("LOG"), MaxSize: 1})
		return
	}
	os.Exit(m.Run())
}

func run(t *testing.T, place string) string {
	t.Helper()
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	program := exec.CommandContext(ctx, self)
	program.Env = append(os.Environ(), "PLACE="+place, "LOG="+filepath.Join(dir, place+".log"))
	said, err := program.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("%s hangs", place)
	}
	if bytes.Contains(said, []byte("deadlock")) {
		t.Fatalf("%s stops with %v: %.200s", place, err, said)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.log"))
	if err != nil {
		t.Fatal(err)
	}
	all := ""
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		all += string(text)
	}
	return all
}

func TestPriceImport(t *testing.T) {
	if !strings.Contains(run(t, "price-import"), "article 4000 has no price\n") {
		t.Error("the reason is not in the log file")
	}
}

func TestStockWorker(t *testing.T) {
	if !strings.Contains(run(t, "stock-worker"), "article 4000 has no price\n") {
		t.Error("the reason is not in the log file")
	}
}

func TestMailGateway(t *testing.T) {
	if lines := strings.Count(run(t, "mail-gateway"), "a letter has left"); lines != 5*articles {
		t.Errorf("%d of %d lines are in the log files", lines, 5*articles)
	}
}

func TestWebShop(t *testing.T) {
	if lines := strings.Count(run(t, "web-shop"), "somebody looks at an article"); lines != 5*articles {
		t.Errorf("%d of %d lines are in the log files", lines, 5*articles)
	}
}

func build(t *testing.T, system, processor string) {
	t.Helper()
	compile := exec.CommandContext(t.Context(), "go", "build", "../..")
	compile.Env = append(os.Environ(), "GOOS="+system, "GOARCH="+processor)
	if out, err := compile.CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, out)
	}
}

func TestTill(t *testing.T) {
	build(t, "windows", "amd64")
}

func TestDoorBox(t *testing.T) {
	build(t, "linux", "arm64")
}
