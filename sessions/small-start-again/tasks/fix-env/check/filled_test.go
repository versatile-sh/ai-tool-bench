//go:build go1.24

package filled

import (
	"testing"

	"github.com/caarlos0/env/v11"
)

type server struct {
	Host string `env:"HOST" envDefault:"localhost"`
}

type settings struct {
	User   string   `env:"USER_NAME" envDefault:"admin"`
	Port   int      `env:"PORT" envDefault:"3000"`
	Debug  bool     `env:"DEBUG" envDefault:"false"`
	Tags   []string `env:"TAGS" envDefault:"a,b"`
	Plain  string   `env:"PLAIN"`
	Server server   `envPrefix:"SERVER_"`
}

func parsed(t *testing.T, before settings, set map[string]string) settings {
	t.Helper()
	if err := env.ParseWithOptions(&before, env.Options{Environment: set, SetDefaultsForZeroValuesOnly: true}); err != nil {
		t.Fatal(err)
	}
	return before
}

func filled() settings {
	return settings{User: "root", Port: 8080, Debug: true, Tags: []string{"x"}, Plain: "old", Server: server{Host: "far"}}
}

func TestValueFromOutsideWins(t *testing.T) {
	got := parsed(t, filled(), map[string]string{"USER_NAME": "user1", "PORT": "9000", "DEBUG": "false", "TAGS": "y,z", "PLAIN": "new", "SERVER_HOST": "near"})
	if got.User != "user1" || got.Port != 9000 || got.Debug || len(got.Tags) != 2 || got.Tags[0] != "y" || got.Plain != "new" || got.Server.Host != "near" {
		t.Errorf("the environment did not win: %+v", got)
	}
	if got = parsed(t, filled(), map[string]string{"PORT": "3000", "USER_NAME": "admin"}); got.Port != 3000 || got.User != "admin" {
		t.Errorf("a variable with the same value as the default did not win: %+v", got)
	}
}

func TestDefaultLeavesAFilledField(t *testing.T) {
	got := parsed(t, filled(), map[string]string{"OTHER": "1"})
	if got.User != "root" || got.Port != 8080 || !got.Debug || len(got.Tags) != 1 || got.Plain != "old" || got.Server.Host != "far" {
		t.Errorf("a default changed a filled field: %+v", got)
	}
}

func TestEmptyFieldGetsTheDefault(t *testing.T) {
	got := parsed(t, settings{}, map[string]string{"OTHER": "1"})
	if got.User != "admin" || got.Port != 3000 || len(got.Tags) != 2 || got.Server.Host != "localhost" {
		t.Errorf("an empty field has no default: %+v", got)
	}
}
