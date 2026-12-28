package session

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
)

func (p *Plan) readStreams(r *Recording, dir string) error {
	for i := range r.Sessions {
		for _, row := range r.Sessions[i].parts() {
			if row.Stream == "" {
				continue
			}
			seen, err := follow(filepath.Join(dir, row.Stream), row.StreamSHA256, p.noGo())
			if err != nil {
				return fmt.Errorf("%s: %w", row.Stream, err)
			}
			if row.ModelMS, row.Trace = seen.reportedMS, seen.finish(row.WallMS); row.Trace != nil {
				row.Breaks = row.Trace.Forecast().Breaks
				if !seen.ended {
					row.count(row.Trace.models())
				}
			}
			row.Internet, row.Program = seen.network.finish(), p.arm(row.Arm).calls(seen.commands)
			row.Program.served(p.arm(row.Arm).Program, row.Trace)
		}
	}
	return nil
}

func (row *Row) count(models map[string]Tokens) {
	row.Models, row.Tokens = models, Tokens{}
	for _, used := range models {
		row.Tokens = row.Tokens.plus(used)
	}
}

func (row *Row) sameAsRequests() error {
	if row.Trace == nil {
		return nil
	}
	asked, said, all := withoutOutput(row.Trace.models()), withoutOutput(row.Models), Tokens{}
	for _, used := range said {
		all = all.plus(used)
	}
	if !maps.Equal(asked, said) || all != row.Tokens.wrote(Tokens{}) {
		return fmt.Errorf("its requests read and stored %+v, and the session has %+v, in all %+v", asked, said, row.Tokens)
	}
	return nil
}

func withoutOutput(models map[string]Tokens) map[string]Tokens {
	out := map[string]Tokens{}
	for model, used := range models {
		if used = used.wrote(Tokens{}); used != (Tokens{}) {
			out[model] = used
		}
	}
	return out
}

func follow(path, want string, noGo bool) (seen *tracer, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	packed, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	seen = newTracer(noGo)
	sum := sha256.New()
	lines := bufio.NewReader(io.TeeReader(packed, sum))
	for {
		line, readErr := lines.ReadBytes('\n')
		seen.read(line)
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, readErr
		}
	}
	if hex.EncodeToString(sum.Sum(nil)) != want {
		return nil, errors.New("the saved stream is not the recorded one")
	}
	return seen, nil
}
