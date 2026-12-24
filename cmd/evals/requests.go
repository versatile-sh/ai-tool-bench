package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/parquet"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/wording"
)

const agentLogs = "https://huggingface.co/datasets/risenlab/agentlogs/resolve/26d873c4774c19038b3bfe53acf5931bf5d5798f/agent_sessions/part_%05d_of_%05d.parquet"

var agentLogsSums = []string{
	"15122865a7cece4d24ccba24eeb774a6d776d68e306345f02f20d8c4b426bad5",
	"83d15bb3a45aaaef40dc760e231a2ecd40afc168e141278e157614a4c6ce3986",
	"a6e796d42d1858da67bac9ff1a2c84f9b31e50515ce770f0ece976b3388da994",
}

func requests(sample string) (texts []string, typed int, err error) {
	if sample != "" {
		texts, err = lines(sample)
		return texts, 0, err
	}
	tasks := []wording.Task{}
	for i, sum := range agentLogsSums {
		name := fmt.Sprintf("agentlogs%d", i)
		spec := result.Input{Kind: "file", URL: fmt.Sprintf(agentLogs, i, len(agentLogsSums)), SHA256: sum}
		dir, err := inputs.Fetch(context.Background(), name, spec)
		if err != nil {
			return nil, 0, err
		}
		err = parquet.Rows(filepath.Join(dir, name), wording.Fields, func(cell []string) error {
			tasks = append(tasks, wording.Task{Session: cell[0], Event: cell[1], Login: cell[2], Account: cell[3], ID: cell[4], Prompt: cell[5]})
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
	}
	texts, typed = wording.OnePerPerson(tasks)
	return texts, typed, nil
}

func lines(path string) (texts []string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	from := bufio.NewScanner(file)
	from.Buffer(nil, 64<<20)
	for from.Scan() {
		var row struct{ Text string }
		if err := json.Unmarshal(from.Bytes(), &row); err != nil {
			return nil, err
		}
		texts = append(texts, row.Text)
	}
	return texts, from.Err()
}

func english(texts []string) (out []wording.Text) {
	for _, text := range texts {
		if t := wording.Read(text); len(t.Words) > 0 && t.English() {
			out = append(out, t)
		}
	}
	return out
}
