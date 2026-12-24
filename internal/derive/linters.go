package derive

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

type lint struct {
	Repository string `json:"repository"`
	Family     string `json:"family"`
	Tool       string `json:"tool"`
	Version    string `json:"version,omitempty"`
	Commit     string `json:"commit,omitempty"`
	Run        int    `json:"run"`
	Machine    string `json:"processor"`
	Time       int    `json:"time_ms"`
	Processor  int    `json:"processor_time_ms"`
	Memory     int    `json:"peak_memory_kib"`
	Findings   int    `json:"findings"`
	Same       *bool  `json:"same_findings"`
}

type builds struct {
	Peer string `json:"golangciVersion"`
	Own  string `json:"vxcCommit"`
}

type workplace struct {
	builds
	Repository string `json:"repo"`
	Commit     string `json:"commit"`
	Run        int    `json:"run"`
	Slot       string `json:"slot"`
	Kind       string `json:"jobKind"`
	Job        string `json:"jobId"`
	Go         string `json:"goVersion"`
	Machine    struct {
		Processor string `json:"cpuModel"`
	} `json:"machine"`
	Prepared struct {
		Files string `json:"workloadSha256"`
	} `json:"prep"`
}

type lintPhase struct {
	Status    string
	Delegated bool
	Exit      int
	Time      float64 `json:"wallS"`
	Processor float64 `json:"cpuS"`
	Memory    float64 `json:"memMiB"`
	Findings  int     `json:"totalFindings"`
	List      string  `json:"findingsSha256"`
}

type lintRun struct {
	workplace
	Tool             string
	Cold, Edit, Noop lintPhase
}

var (
	peerRelease = regexp.MustCompile(`golangci-lint has version (\d+\.\d+\.\d+) `)
	ownRelease  = regexp.MustCompile(`(?m)^## \[Unreleased\]\s+^## \[(\d+\.\d+\.\d+)\]`)
)

var origins = map[string]string{
	"hashicorp/terraform": "terraform", "opentofu/opentofu": "terraform",
	"gogs/gogs": "gogs", "go-gitea/gitea": "gogs",
	"v2ray/v2ray-core": "v2ray", "v2fly/v2ray-core": "v2ray", "XTLS/Xray-core": "v2ray",
}

func linted(phase func(lintRun) lintPhase) func(folders) ([]lint, error) {
	return func(from folders) ([]lint, error) {
		peer, err := lintRuns(from, "golangci")
		if err != nil {
			return nil, err
		}
		own, err := lintRuns(from, "vxc")
		if err != nil {
			return nil, err
		}
		if len(peer) != len(own) {
			return nil, fmt.Errorf("%d runs of golangci-lint and %d runs of vxc", len(peer), len(own))
		}
		theirs, ours, err := releases(from, peer)
		if err != nil {
			return nil, err
		}
		var rows []lint
		agreed := true
		for i, a := range peer {
			b := own[i]
			if a.workplace != b.workplace || a.builds != peer[0].builds {
				return nil, fmt.Errorf("%s, run %d: the two tools did not get the same machine, files and versions", a.Repository, a.Run)
			}
			agreed = agreed && phase(a).List == phase(b).List && phase(a).Exit == phase(b).Exit
			first, second := a.row(phase(a)), b.row(phase(b))
			first.Version, second.Version, second.Commit = theirs, ours, b.Own
			if i+1 == len(peer) || peer[i+1].Repository != a.Repository {
				right, answer := true, agreed
				first.Same, second.Same, agreed = &right, &answer, true
			}
			rows = append(rows, first, second)
		}
		slices.SortFunc(rows, func(a, b lint) int {
			return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Tool, b.Tool), cmp.Compare(a.Run, b.Run))
		})
		return rows, nil
	}
}

func releases(from folders, runs []lintRun) (peer, own string, err error) {
	if len(runs) == 0 {
		return "", "", errors.New("no run was measured")
	}
	if peer, err = matched(runs[0].Peer, peerRelease); err != nil || from["changes"] == "" {
		return peer, "", err
	}
	own, err = said(from, "changes", ownRelease)
	return peer, own, err
}

func said(from folders, input string, pattern *regexp.Regexp) (string, error) {
	text, err := os.ReadFile(filepath.Join(from[input], input))
	if err != nil {
		return "", err
	}
	found, err := matched(string(text), pattern)
	if err != nil {
		return "", fmt.Errorf("%s: %w", input, err)
	}
	return found, nil
}

func matched(text string, pattern *regexp.Regexp) (string, error) {
	found := pattern.FindStringSubmatch(text)
	if found == nil {
		return "", fmt.Errorf("nothing matches %s", pattern)
	}
	return found[1], nil
}

func lintRuns(from folders, tool string) ([]lintRun, error) {
	runs, err := decoded[lintRun](filepath.Join(from[tool], tool))
	if err != nil {
		return nil, err
	}
	runs = slices.DeleteFunc(runs, func(r lintRun) bool { return r.Slot != "main" || r.Kind != "tools" })
	for _, r := range runs {
		for _, p := range []lintPhase{r.Cold, r.Edit, r.Noop} {
			if r.Tool != tool || p.Status != "ok" || p.Delegated || p.List == "" {
				return nil, fmt.Errorf("%s, run %d: %s has no result of its own", r.Repository, r.Run, tool)
			}
		}
	}
	slices.SortFunc(runs, func(a, b lintRun) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Run, b.Run))
	})
	return runs, nil
}

func (r lintRun) row(p lintPhase) lint {
	return lint{
		Repository: r.Repository, Family: cmp.Or(origins[r.Repository], r.Repository), Tool: r.Tool, Run: r.Run, Machine: r.Machine.Processor,
		Time: milliseconds(p.Time), Processor: milliseconds(p.Processor), Memory: int(math.Round(p.Memory * 1024)), Findings: p.Findings,
	}
}
