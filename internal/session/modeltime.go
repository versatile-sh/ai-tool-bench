package session

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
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
					row.reasoned()
				}
			}
			row.Internet = seen.network.finish()
		}
	}
	return nil
}

func (row *Row) reasoned() {
	row.Tokens.Thinking = 0
	for model, used := range row.Models {
		used.Thinking = 0
		for _, ask := range row.Trace.Requests {
			if ask.Model == model {
				used.Thinking += ask.Tokens.Thinking
			}
		}
		row.Models[model] = used
		row.Tokens.Thinking += used.Thinking
	}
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
