// Command mapdoor-client stands where `docker` stands in a session and sends the calls of the map to the door.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/mapdoor"
)

const socket = "/inputs/door/map.sock"

var makes = [][]string{{"extract", ".", "--code-only"}, {"cluster-only", ".", "--no-viz", "--no-label"}}

func main() {
	code, err := run(os.Args[1:], socket, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "map door:", err)
		code = 125
	}
	os.Exit(code)
}

func run(args []string, at string, out, errs io.Writer) (int, error) {
	if len(args) == 1 && args[0] == "--version" {
		_, err := fmt.Fprintln(out, "Docker version 0, a door to one map")
		return 0, err
	}
	request, draft, err := read(args)
	if err != nil {
		return 0, err
	}
	conn, err := (&net.Dialer{}).DialContext(context.Background(), "unix", at)
	if err != nil {
		return 0, err
	}
	defer func() { _ = conn.Close() }()
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return 0, err
	}
	var reply mapdoor.Reply
	if err := json.NewDecoder(conn).Decode(&reply); err != nil {
		return 0, err
	}
	if len(reply.Proof) > 0 {
		if err := os.WriteFile(filepath.Join(draft, "graph.json"), reply.Proof, 0o600); err != nil {
			return 0, err
		}
	}
	_, first := out.Write(reply.Out)
	_, second := errs.Write(reply.Err)
	return reply.Code, errors.Join(first, second)
}

func read(args []string) (request mapdoor.Request, draft string, err error) {
	var here string
	for i, arg := range args {
		switch {
		case arg == "--workdir" && i+1 < len(args):
			here = args[i+1]
		case strings.HasPrefix(arg, "GRAPHIFY_OUT="):
			draft = strings.TrimPrefix(arg, "GRAPHIFY_OUT=")
		case arg == "-m" && i+1 < len(args):
			words := args[i+2:]
			step := slices.IndexFunc(makes, func(m []string) bool { return slices.Equal(m, words) })
			if step >= 0 {
				return mapdoor.Request{Make: step + 1}, draft, nil
			}
			return mapdoor.Request{Here: here, Words: words}, draft, nil
		}
	}
	return request, "", errors.New("only the calls of the map go through here")
}
