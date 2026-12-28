package sandbox

import (
	"net"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const (
	outside = "go.dev"
	other   = "example.com"
)

func TestAGateLeadsToItsHostsAndNowhereElse(t *testing.T) {
	if testing.Short() {
		t.Skip("it needs a way to " + outside)
	}
	t.Parallel()
	client := http.Client{Timeout: 20 * time.Second}
	reply, err := client.Head("https://" + outside + "/")
	if err != nil {
		t.Fatalf("%s cannot be reached from this computer, so nobody looked through the gate: %v", outside, err)
	}
	if err := reply.Body.Close(); err != nil {
		t.Fatal(err)
	}
	gate, err := OpenGate(t.Context(), outside+":443")
	if err != nil {
		t.Fatal(err)
	}
	place, err := exec.CommandContext(t.Context(), "docker", "inspect", "--format", "{{.HostConfig.CpusetCpus}}", gate.name).Output()
	if err != nil || strings.TrimSpace(string(place)) != strings.Join(ours(), ",") {
		t.Errorf("the gate runs on the processors %q and not on those of this program: %v", place, err)
	}
	command := `ask() { curl -s -o /dev/null -m 20 -w "$1 %{http_code}\n" "$@" || echo "$1 failed"; }
ask https://` + outside + `/
ask https://` + other + `/
ask http://` + other + `/
ask https://` + outside + `:80/
ask https://` + outside + `/ --noproxy '*'
ask https://1.1.1.1/ --noproxy '*'
echo "it is $(hostname -i)"
echo "routes to the outside: $(awk '$2 == "00000000"' /proc/net/route | wc -l)"
node -e 'require("http").createServer((q, r) => r.end("mine")).listen(8080, "127.0.0.1")' & sleep 1
curl -s -m 20 http://127.0.0.1:8080/; echo; kill $!`
	said, code, err := Box{Gate: gate, Timeout: time.Minute}.Run(t.Context(), command, "")
	if err != nil || code != 0 {
		t.Errorf("exit code %d, %v:\n%s", code, err, said)
	}
	for _, line := range []string{
		"https://" + outside + "/ 200",
		"https://" + other + "/ failed",
		"http://" + other + "/ 403",
		"https://" + outside + ":80/ failed",
		"https://1.1.1.1/ failed",
		"routes to the outside: 0",
		"mine",
	} {
		if !strings.Contains(said, line+"\n") {
			t.Errorf("%q is missing in:\n%s", line, said)
		}
	}
	if n := strings.Count(said, " failed\n"); n != 4 {
		t.Errorf("%d addresses failed, not 4:\n%s", n, said)
	}
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(said, "it is ")
	inside, _, _ := strings.Cut(after, "\n")
	for _, address := range addresses {
		if around, ok := address.(*net.IPNet); ok && (net.ParseIP(inside) == nil || around.Contains(net.ParseIP(inside))) {
			t.Errorf("this computer has %s in the network of the container %q", around, inside)
		}
	}
	refused := gate.Refused()
	if len(refused) != 3 || refused[other+":443"] != 1 || refused[other] != 1 || refused[outside+":80"] != 1 {
		t.Errorf("the gate refused %v", refused)
	}
	if err := gate.Close(t.Context()); err != nil {
		t.Error(err)
	}
	for _, args := range [][]string{{"network", "inspect", gate.network}, {"container", "inspect", gate.name}} {
		if exec.CommandContext(t.Context(), "docker", args...).Run() == nil {
			t.Errorf("the %s of the gate stayed", args[0])
		}
	}
}

func TestAGateSurvivesRefusedCallersThatCutTheirConnections(t *testing.T) {
	t.Parallel()
	gate, err := OpenGate(t.Context(), other+":443")
	if err != nil {
		t.Fatal(err)
	}
	command := `cat >/tmp/cut.mjs <<'END'
import { connect } from 'node:net'
const call = (text, wait) => new Promise((ok) => {
  let said = ''
  const s = connect(3128, 'gate', () => {
    s.write(text)
    if (wait >= 0) setTimeout(() => { s.resetAndDestroy(); ok('cut') }, wait)
  })
  s.on('data', (d) => (said += d))
  s.on('error', () => ok('error'))
  s.on('close', () => ok(said))
})
const no = 'CONNECT registry.example:443 HTTP/1.1\r\nHost: registry.example\r\n\r\n'
for (let i = 0; i < 100; i++) await Promise.all([call(no, i % 4), call(no.slice(0, 20), i % 3), call('no words of http\r\n\r\n', i % 2), call(no, -1)])
console.log('refused with', JSON.stringify(await call(no, -1)))
console.log((await call('GET http://registry.example/ HTTP/1.1\r\nHost: registry.example\r\nConnection: close\r\n\r\n', -1)).split('\r\n')[0])
END
node /tmp/cut.mjs`
	said, code, err := Box{Gate: gate, Timeout: time.Minute}.Run(t.Context(), command, "")
	if err != nil || code != 0 || !strings.Contains(said, "refused with \"\"\n") || !strings.Contains(said, "HTTP/1.1 403 Forbidden\n") {
		t.Errorf("exit code %d, %v:\n%s", code, err, said)
	}
	select {
	case <-gate.Gone():
		t.Error("the gate has ended")
	default:
	}
	if n := gate.Refused()["registry.example:443"]; n < 101 {
		t.Errorf("%d calls were refused", n)
	}
	if err := remove(t.Context(), gate.name); err != nil {
		t.Fatal(err)
	}
	select {
	case <-gate.Gone():
	case <-time.After(20 * time.Second):
		t.Error("nobody hears that the gate has ended")
	}
	if err := gate.Close(t.Context()); err != nil {
		t.Error(err)
	}
}
