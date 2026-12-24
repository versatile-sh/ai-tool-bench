package main

import (
	"log/slog"
	"os"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

func main() {
	file := &lumberjack.Logger{Filename: os.Args[1], MaxSize: 1}
	defer file.Close()
	slog.SetDefault(slog.New(slog.NewJSONHandler(file, nil)))
	text := strings.Repeat("x", 100)
	for i := 0; i < 12000; i++ {
		slog.Info("sent", "number", i, "text", text)
	}
}
