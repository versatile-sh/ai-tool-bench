//go:build go1.24

package describe

import (
	"strings"
	"testing"

	"github.com/caarlos0/env/v11"
)

type database struct {
	Host string `env:"HOST" envDefault:"localhost"`
	User string `env:"USER,required"`
}

type config struct {
	Token string   `env:"TOKEN,required"`
	Port  int      `env:"PORT" envDefault:"8080"`
	DB    database `envPrefix:"DB_"`
	Level string   `env:"LEVEL" envDefault:"info"`
}

func lines(t *testing.T) []string {
	t.Helper()
	text, err := env.Describe(&config{})
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i := range all {
		all[i] = strings.TrimRight(all[i], " \r")
	}
	return all
}

func has(t *testing.T, want string) {
	t.Helper()
	all := lines(t)
	for _, one := range all {
		if one == want {
			return
		}
	}
	t.Errorf("no line %q in %q", want, all)
}

func TestADefaultHasOurForm(t *testing.T) {
	has(t, "PORT => 8080")
	has(t, "LEVEL => info")
}

func TestARequiredOneHasOurWords(t *testing.T) {
	has(t, "TOKEN => ask the ops desk")
}

func TestAVariableInsideAnotherStruct(t *testing.T) {
	has(t, "DB_HOST => localhost")
	has(t, "DB_USER => ask the ops desk")
}

func TestTheOrderOfTheStruct(t *testing.T) {
	names := []string{}
	for _, one := range lines(t) {
		names = append(names, strings.Fields(one + " -")[0])
	}
	if got := strings.Join(names, " "); got != "TOKEN PORT DB_HOST DB_USER LEVEL" {
		t.Errorf("the order is %s", got)
	}
}

func TestAValueThatIsSetDoesNotShow(t *testing.T) {
	t.Setenv("PORT", "9999")
	t.Setenv("TOKEN", "s3cret-value")
	if text := strings.Join(lines(t), " "); strings.Contains(text, "9999") || strings.Contains(text, "s3cret-value") {
		t.Errorf("the list has what is set: %s", text)
	}
}

func TestSomethingElseGivesAnError(t *testing.T) {
	if text, err := env.Describe(42); err == nil {
		t.Errorf("a number gives %q and no error", text)
	}
}
