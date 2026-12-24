package main

import (
	"log"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

func main() {
	file := &lumberjack.Logger{Filename: os.Args[1]}
	l := log.New(file, "", 0)
	l.Println("one")
	l.Panicln("reason")
}
