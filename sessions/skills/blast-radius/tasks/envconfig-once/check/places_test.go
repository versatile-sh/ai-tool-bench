//go:build go1.24

package places

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kelseyhightower/envconfig"
)

type bucket struct{ address string }

func (b *bucket) Decode(value string) error {
	b.address = value
	return nil
}

func process(t *testing.T, prefix string, settings any) {
	t.Helper()
	if err := envconfig.Process(prefix, settings); err != nil {
		t.Fatal(err)
	}
}

func TestStorage(t *testing.T) {
	t.Setenv("BACKUP_STORAGE", "pictures.example")
	chosen := &bucket{}
	settings := struct {
		Storage any `envconfig:"STORAGE"`
	}{Storage: chosen}
	process(t, "backup", &settings)
	if chosen.address != "pictures.example" {
		t.Errorf("the address is %q", chosen.address)
	}
}

func TestQueue(t *testing.T) {
	t.Setenv("PRINTER_QUEUE", "queue.example")
	chosen := &bucket{}
	settings := struct {
		Queue envconfig.Decoder `envconfig:"QUEUE"`
	}{Queue: chosen}
	process(t, "printer", &settings)
	if chosen.address != "queue.example" {
		t.Errorf("the address is %q", chosen.address)
	}
}

func setAll(name string) error {
	text, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	for line := range strings.Lines(string(text)) {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return nil
}

type envFile string

func (f *envFile) Decode(name string) error {
	*f = envFile(name)
	return setAll(name)
}

func write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSettingsFile(t *testing.T) {
	name := filepath.Join(t.TempDir(), "shop.env")
	write(t, name, "SHOP_PORT=8443\nSHOP_CURRENCY=EUR\n")
	t.Setenv("SHOP_FILE", name)
	var settings struct {
		File     envFile
		Port     int
		Currency string
	}
	process(t, "shop", &settings)
	if settings.Port != 8443 || settings.Currency != "EUR" {
		t.Errorf("port %d and currency %q", settings.Port, settings.Currency)
	}
}

func TestReload(t *testing.T) {
	type limits struct {
		Speed  int
		Weight int
	}
	name := filepath.Join(t.TempDir(), "limits.env")
	for _, want := range []limits{{50, 1000}, {70, 1200}} {
		write(t, name, map[int]string{50: "LIFT_SPEED=50\nLIFT_WEIGHT=1000\n", 70: "LIFT_SPEED=70\nLIFT_WEIGHT=1200\n"}[want.Speed])
		if err := setAll(name); err != nil {
			t.Fatal(err)
		}
		var got limits
		process(t, "lift", &got)
		if got != want {
			t.Errorf("%v and not %v", got, want)
		}
	}
}

func TestTwoDatabases(t *testing.T) {
	type database struct {
		Host string `required:"true"`
		Pool struct{ Size int }
	}
	t.Setenv("PRIMARY_HOST", "one.example")
	t.Setenv("PRIMARY_POOL_SIZE", "10")
	t.Setenv("REPLICA_HOST", "two.example")
	t.Setenv("REPLICA_POOL_SIZE", "20")
	var primary, replica database
	process(t, "PRIMARY", &primary)
	process(t, "REPLICA", &replica)
	if primary.Host != "one.example" || primary.Pool.Size != 10 {
		t.Errorf("the first one is %v", primary)
	}
	if replica.Host != "two.example" || replica.Pool.Size != 20 {
		t.Errorf("the second one is %v", replica)
	}
}

type oven struct {
	Heat int `unit:"degrees" default:"180"`
	Time int `unit:"minutes" default:"25"`
}

func page(t *testing.T, format string) string {
	t.Helper()
	var out strings.Builder
	if err := envconfig.Usagef("oven", &oven{}, &out, format); err != nil {
		t.Error(err)
	}
	return out.String()
}

func TestHelpPage(t *testing.T) {
	if got := page(t, "{{range .}}{{.Key}} in {{.Tags.Get \"unit\"}}\n{{end}}"); got != "OVEN_HEAT in degrees\nOVEN_TIME in minutes\n" {
		t.Errorf("the page is %q", got)
	}
}

func TestManual(t *testing.T) {
	if got := page(t, "{{range .}}{{usage_key .}} is {{usage_default .}}\n{{end}}"); got != "OVEN_HEAT is 180\nOVEN_TIME is 25\n" {
		t.Errorf("the page is %q", got)
	}
}

func TestCloudSync(t *testing.T) {
	t.Setenv("SYNC_E_C2_REGION", "north")
	var settings struct {
		EC2Region string `split_words:"true"`
	}
	process(t, "sync", &settings)
	if settings.EC2Region != "north" {
		t.Errorf("the region is %q", settings.EC2Region)
	}
}

func TestWebCrawler(t *testing.T) {
	t.Setenv("CRAWLER_HTTP_PROXY_URL", "proxy.example")
	var settings struct {
		HTTPProxyURL string `split_words:"true"`
	}
	process(t, "crawler", &settings)
	if settings.HTTPProxyURL != "proxy.example" {
		t.Errorf("the proxy is %q", settings.HTTPProxyURL)
	}
}
