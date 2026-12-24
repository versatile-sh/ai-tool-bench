// Command fakemodel serves a scripted model on 127.0.0.1 and runs one command that talks to it.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
)

func main() {
	code, err := run(context.Background(), os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "fakemodel:", err)
		os.Exit(70)
	}
	os.Exit(code)
}

func run(ctx context.Context, args []string) (int, error) {
	if len(args) < 3 {
		return 0, errors.New("usage: fakemodel SCRIPT LOG COMMAND [ARGUMENT...]")
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		return 0, err
	}
	var script fakemodel.Script
	if err := json.Unmarshal(raw, &script); err != nil {
		return 0, fmt.Errorf("%s: %w", args[0], err)
	}
	log, err := os.OpenFile(args[1], os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, errors.Join(err, log.Close())
	}
	server := &http.Server{Handler: fakemodel.New(script, log), ReadHeaderTimeout: time.Minute}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	command := exec.CommandContext(ctx, args[2], args[3:]...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	command.Env = append(os.Environ(), "ANTHROPIC_BASE_URL=http://"+listener.Addr().String())
	ran := command.Run()
	closed := server.Close()
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		closed = errors.Join(closed, err)
	}
	if err := errors.Join(closed, log.Close()); err != nil {
		return 0, err
	}
	var exit *exec.ExitError
	if errors.As(ran, &exit) {
		return exit.ExitCode(), nil
	}
	return 0, ran
}
