package sandbox

import (
	"bufio"
	"cmp"
	"context"
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"strings"
	"sync"
)

//go:embed gate.mjs
var gateProgram string

const (
	gateAddress = "http://gate:3128"
	itself      = "127.0.0.1,localhost"
)

// Gate is the only way out for containers without a network of their own. It leads to a few hosts and refuses every other one.
type Gate struct {
	name, network string
	process       *exec.Cmd
	ended         chan struct{}

	mu      sync.Mutex
	refused map[string]int
}

// OpenGate starts a gate to hosts such as api.anthropic.com:443. Whoever opens it closes it, or its container and its network stay.
func OpenGate(ctx context.Context, hosts ...string) (g *Gate, err error) {
	if err := Prepare(ctx); err != nil {
		return nil, cmp.Or(ctx.Err(), err)
	}
	id := rand.Text()
	g = &Gate{name: "aibench-gate-" + id, network: "aibench-" + id, ended: make(chan struct{}), refused: map[string]int{}}
	if err := docker(ctx, "network", "create", "--internal", "--opt", "com.docker.network.bridge.gateway_mode_ipv4=isolated", g.network); err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			g, err = nil, errors.Join(err, g.Close(ctx))
		}
	}()
	g.process = exec.CommandContext(context.WithoutCancel(ctx), "docker", append([]string{
		"run", "--rm", "-i", "--init", "--pull", "never", "--platform", platform, "--name", g.name,
		"--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--user", resident, "--log-driver", "none",
		"--memory", "256m", "--cpus", "1", "--cpuset-cpus", strings.Join(ours(), ","), "--pids-limit", "64",
		Image, "node", "--input-type=module", "-",
	}, hosts...)...)
	g.process.Stdin = strings.NewReader(gateProgram)
	out, err := g.process.StdoutPipe()
	if err != nil {
		return g, err
	}
	if err := g.process.Start(); err != nil {
		return g, err
	}
	open := make(chan struct{})
	go g.listen(bufio.NewScanner(out), open)
	select {
	case <-open:
	case <-g.ended:
		return g, errors.New("the gate did not start")
	case <-ctx.Done():
		return g, ctx.Err()
	}
	return g, docker(ctx, "network", "connect", "--alias", "gate", g.network, g.name)
}

func (g *Gate) listen(lines *bufio.Scanner, open chan struct{}) {
	defer close(g.ended)
	for lines.Scan() {
		if host, no := strings.CutPrefix(lines.Text(), "refused "); no {
			g.mu.Lock()
			g.refused[host]++
			g.mu.Unlock()
		} else if lines.Text() == "open" {
			close(open)
		}
	}
}

// Gone is closed when the gate has ended, by itself or with Close. Nothing leads out from then on.
func (g *Gate) Gone() <-chan struct{} { return g.ended }

// Refused says how often somebody asked for each host that the gate does not lead to.
func (g *Gate) Refused() map[string]int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return maps.Clone(g.refused)
}

// Close removes the container and the network of the gate, also when the context has ended.
func (g *Gate) Close(ctx context.Context) error {
	ctx = context.WithoutCancel(ctx)
	var err error
	if g.process != nil && g.process.Process != nil {
		err = remove(ctx, g.name)
		<-g.ended
		_ = g.process.Wait()
	}
	return errors.Join(err, docker(ctx, "network", "rm", g.network))
}

func ours() []string {
	if len(pinned) > 0 {
		return pinned
	}
	return usable()
}

func docker(ctx context.Context, args ...string) error {
	if out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput(); err != nil {
		return cmp.Or(ctx.Err(), fmt.Errorf("docker %s: %w: %s", strings.Join(args[:2], " "), err, head(out)))
	}
	return nil
}
