package main

import (
	"log"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

func main() {
	file := &lumberjack.Logger{Filename: os.Args[1]}
	defer file.Close()
	logger := log.New(file, "", log.LstdFlags)
	logger.Println("article 1")
	logger.Println("article 2")
	logger.Fatalf("article 3 has no price")
}
