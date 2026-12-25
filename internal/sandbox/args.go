package sandbox

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const systemPath = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

var proxies = []string{"HTTP_PROXY", "HTTPS_PROXY", "FTP_PROXY", "ALL_PROXY", "NO_PROXY"}

func (b Box) args(name string) ([]string, error) {
	args := []string{
		"--rm", "-i", "--init", "--pull", "never", "--platform", platform, "--name", name,
		"--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--hostname", "dev", "--user", b.user(), "--log-driver", "none",
		"--memory", "2g", "--cpus", "2", "--pids-limit", "256",
		"--tmpfs", "/home/dev:mode=1777", "--tmpfs", "/tmp:mode=1777",
	}
	if b.Gate != nil {
		args = append(args, "--network", b.Gate.network)
	} else if !b.Network {
		args = append(args, "--network", "none")
	}
	for _, input := range slices.Sorted(maps.Keys(b.Inputs)) {
		if err := mount(&args, b.Inputs[input], "/inputs/"+input, "readonly"); err != nil {
			return nil, err
		}
	}
	if b.Case != "" {
		if err := mount(&args, b.Case, "/case", "readonly"); err != nil {
			return nil, err
		}
	}
	if b.Work != "" {
		if err := mount(&args, b.Work, "/work"); err != nil {
			return nil, err
		}
	}
	env := b.env()
	for _, key := range slices.Sorted(maps.Keys(env)) {
		args = append(args, "-e", key+"="+env[key])
	}
	for _, key := range b.PassEnv {
		if strings.Contains(key, "=") {
			return nil, fmt.Errorf("only the name of a passed variable may be given, not %q", key[:strings.Index(key, "=")+1])
		}
		args = append(args, "-e", key)
	}
	return append(args, "-w", b.workdir(), Image), nil
}

func (b Box) workdir() string {
	switch {
	case b.Workdir != "":
		return b.Workdir
	case b.Case != "":
		return "/case"
	default:
		return "/"
	}
}

func (b Box) env() map[string]string {
	env := map[string]string{
		"HOME":                "/home/dev",
		"PATH":                strings.Join(append(slices.Clone(b.Path), systemPath), ":"),
		"LC_ALL":              "C.UTF-8",
		"TZ":                  "UTC",
		"TERM":                "dumb",
		"DO_NOT_TRACK":        "1",
		"GIT_TEST_DATE_NOW":   strconv.Itoa(Now),
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_CONFIG_COUNT":    "1",
		"GIT_CONFIG_KEY_0":    "safe.directory",
		"GIT_CONFIG_VALUE_0":  "*",
	}
	for _, name := range proxies {
		value := ""
		switch {
		case b.Gate != nil && name == "NO_PROXY":
			value = itself
		case b.Gate != nil && strings.HasPrefix(name, "HTTP"):
			value = gateAddress
		}
		env[name], env[strings.ToLower(name)] = value, value
	}
	for input := range b.Inputs {
		env["INPUT_"+strings.ToUpper(input)] = "/inputs/" + input
	}
	maps.Copy(env, b.Env)
	return env
}

func mount(args *[]string, folder, target string, options ...string) error {
	full, err := filepath.Abs(folder)
	if err != nil {
		return err
	}
	var spec bytes.Buffer
	w := csv.NewWriter(&spec)
	if err := w.Write(append([]string{"type=bind", "src=" + full, "dst=" + target}, options...)); err != nil {
		return err
	}
	w.Flush()
	*args = append(*args, "--mount", strings.TrimSuffix(spec.String(), "\n"))
	return w.Error()
}
