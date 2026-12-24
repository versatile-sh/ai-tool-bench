package main

import (
	"log"
	"os"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

type remote struct{ address string }

func (r *remote) Decode(value string) error {
	r.address = value
	return nil
}

type loader struct{}

func (*loader) Decode(string) error { return os.Setenv("A_PORT", "99") }

func check(err error, ok bool) {
	if err != nil || !ok {
		log.Fatalf("broken: %v", err)
	}
}

func main() {
	switch os.Args[1] {
	case "storage":
		os.Setenv("A_STORAGE", "x")
		storage := &remote{}
		settings := struct{ Storage any }{storage}
		check(envconfig.Process("a", &settings), storage.address == "x")
	case "settings-file":
		os.Setenv("A_FILE", "x")
		var settings struct {
			File loader
			Port int
		}
		check(envconfig.Process("a", &settings), settings.Port == 99)
	case "help-page":
		var settings struct {
			Port int `unit:"number"`
		}
		var out strings.Builder
		err := envconfig.Usagef("a", &settings, &out, `{{range .}}{{.Key}}:{{.Tags.Get "unit"}}{{end}}`)
		check(err, out.String() == "A_PORT:number")
	case "cloud-sync":
		os.Setenv("SYNC_E_C2_REGION", "south")
		var settings struct {
			EC2Region string `split_words:"true"`
		}
		check(envconfig.Process("sync", &settings), settings.EC2Region == "south")
	}
}
