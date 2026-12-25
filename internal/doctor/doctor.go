// Package doctor looks at a computer and says whether the benchmark can run on it, with the repair for each fault.
package doctor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os/exec"
	"slices"
	"strings"
	"unicode"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

// State is what one look found.
type State string

// A fault stops the work. A note does not, but a reader should know it.
const (
	Fine  State = "ok"
	Note  State = "note"
	Fault State = "fault"
)

// Finding is one thing that was looked at; Repair says what to do about a note or a fault.
type Finding struct {
	Name   string
	State  State
	Says   string
	Repair string
}

const (
	gigabyte = 1 << 30

	perContainer = 2 * gigabyte
	processors   = 2

	hundredMegabytes = 100_000_000
)

// Host is the computer as the looks see it. OnThisComputer fills it, and a test invents one.
type Host struct {
	OS, Arch   string
	Processors int
	// Cache is the folder of the downloads, and Missing names the servers of those that are not there yet.
	Cache   string
	Missing []string
	// Needs is the room on the disk that everything takes which is not in that folder yet.
	Needs inputs.Need
	// Licence and Key name the variables that can hold a sign-in; their values are never shown.
	Licence, Key string
	// Sides is how many sessions of a plan start together.
	Sides int

	Lookup func(name string) (string, bool)
	Run    func(ctx context.Context, name string, args ...string) (string, error)
	// Memory and Room are in bytes: what programs can still use, and what is free on the disk of a folder.
	Memory func() (int64, error)
	Room   func(folder string) (int64, error)
	// Answers asks a server for anything; every answer counts.
	Answers func(ctx context.Context, server string) error
	// Container starts one in the pinned image, which it gets first. It lets the container read a file below a folder,
	// or write one there as the user of this computer.
	Container func(ctx context.Context, folder string, write bool) error
	Load      func(ctx context.Context) (session.Computer, error)
}

// Look returns what a test without a model needs and, if asked, what a recording with Claude needs besides.
// It starts no session and signs in nowhere.
func (h Host) Look(ctx context.Context, sessions bool) (tests, recordings []Finding) {
	docker, most := h.docker(ctx)
	tests = []Finding{h.system(), h.processors(), h.memory(most), h.disk(), h.git(ctx), docker}
	if len(h.Missing) > 0 {
		tests = append(tests, h.network(ctx))
	}
	works := docker.State != Fault
	if works {
		container := h.container(ctx)
		tests, works = append(tests, container), container.State != Fault
	}
	if !sessions {
		return tests, nil
	}
	if works {
		recordings = append([]Finding{h.workspace(ctx)}, h.quiet(ctx)...)
	}
	return tests, append(recordings, h.sides(), h.signIn())
}

func (h Host) sides() Finding {
	f := Finding{Name: "sides", State: Fine, Says: fmt.Sprintf("%d start together, and each gets %d processors", h.Sides, processors)}
	if need := h.Sides * processors; need > h.Processors {
		f.State, f.Says = Note, fmt.Sprintf("%d start together and need %d processors, %d each; there are %d", h.Sides, need, processors, h.Processors)
		f.Repair = "add --processors-each 1 to record and to judge"
	}
	if h.Sides > h.Processors {
		f.Repair = "use a computer with more processors; here sessions share them, so most times are left out, and prices and answers still count"
	}
	return f
}

func (h Host) system() Finding {
	f := Finding{Name: "system", State: Fine, Says: h.OS + " on " + h.Arch}
	if h.OS == "linux" && h.Arch == "amd64" {
		return f
	}
	f.State = Note
	f.Says += "; the containers are made for linux on amd64, so Docker has to imitate that processor here"
	f.Repair = "nobody has proven that such a computer gives the same bytes; to repeat a result, use Linux on x86-64"
	return f
}

func (h Host) processors() Finding {
	f := Finding{Name: "processors", State: Fine, Says: fmt.Sprint(h.Processors)}
	if h.Processors < processors {
		f.State = Fault
		f.Says += fmt.Sprintf(", and each container asks for %d", processors)
		f.Repair = "use a computer with two processors or more"
	}
	return f
}

func (h Host) memory(most int) Finding {
	f := Finding{Name: "memory", State: Fine}
	free, err := h.Memory()
	if err != nil {
		f.State, f.Says, f.Repair = Note, "unknown: "+err.Error(), fmt.Sprintf("a container may use up to %s; give Docker that much for each one that runs", size(perContainer))
		return f
	}
	usual := max(1, h.Processors/processors)
	if most == 0 {
		most = usual
	}
	jobs := max(1, min(most, int(free/perContainer)))
	f.Says = fmt.Sprintf("%s can be used, enough for %s at once", size(free), containers(jobs))
	switch {
	case free < perContainer:
		f.State, f.Says = Note, fmt.Sprintf("%s can be used, and one container may need %s", size(free), size(perContainer))
		f.Repair = "close other programs, and add --jobs 1"
	case jobs < usual:
		f.State = Note
		f.Repair = fmt.Sprintf("add --jobs %d, because %d would start otherwise", jobs, usual)
	}
	return f
}

func (h Host) disk() Finding {
	f := Finding{Name: "disk", State: Fine}
	free, err := h.Room(h.Cache)
	if err != nil {
		f.State, f.Says, f.Repair = Note, "unknown: "+err.Error(), "the missing downloads take up to "+decimal(h.Needs.Together)
		return f
	}
	f.Says = decimal(free) + " free, and "
	elsewhere := "free some room, or keep the downloads on another disk with --cache <folder>"
	switch {
	case free < h.Needs.Largest:
		f.State, f.Repair = Fault, elsewhere
		f.Says += "the missing downloads of one test alone take up to " + decimal(h.Needs.Largest)
	case free < h.Needs.Together:
		f.State, f.Repair = Note, elsewhere
		f.Says += "the missing downloads take up to " + decimal(h.Needs.Together) + " together; each test alone has room"
	case h.Needs.Together > 0:
		f.Says += "the missing downloads take up to " + decimal(h.Needs.Together)
	case len(h.Needs.Unmeasured) == 0:
		f.Says += "every download is there"
	default:
		f.Says += "some downloads are missing"
	}
	if len(h.Needs.Unmeasured) > 0 {
		f.Says += "; nobody has measured how much these take: " + strings.Join(h.Needs.Unmeasured, ", ")
	}
	return f
}

func (h Host) git(ctx context.Context) Finding {
	out, err := h.Run(ctx, "git", "--version")
	if err != nil {
		return Finding{"git", Fault, "it does not start: " + short(out, err), "install git: https://git-scm.com/downloads"}
	}
	return Finding{Name: "git", State: Fine, Says: strings.TrimPrefix(strings.TrimSpace(out), "git version ")}
}

func (h Host) docker(ctx context.Context) (found Finding, most int) {
	f := Finding{Name: "docker", State: Fine}
	out, err := h.Run(ctx, "docker", "version", "--format", "{{.Server.Version}}")
	if err != nil {
		f.State = Fault
		f.Says, f.Repair = dockerFault(out, err)
		return f, 0
	}
	f.Says = strings.TrimSpace(out)
	out, err = h.Run(ctx, "docker", "info", "--format", "{{.NCPU}} {{.OSType}}")
	var all int
	var kind string
	if err == nil {
		_, err = fmt.Sscan(out, &all, &kind)
	}
	switch {
	case err != nil:
		f.State, f.Says, f.Repair = Note, f.Says+"; it does not say how many processors it has", "look at what `docker info` prints"
	case kind != "linux":
		f.State, f.Says, f.Repair = Fault, f.Says+"; it runs "+kind+" containers", "switch Docker to Linux containers"
	case all < h.Processors:
		most = max(1, all/processors)
		f.State, f.Says = Note, f.Says+fmt.Sprintf("; it may use %d of %d processors", all, h.Processors)
		f.Repair = fmt.Sprintf("give Docker all processors in its settings, or add --jobs %d", most)
	}
	return f, most
}

func dockerFault(out string, err error) (says, repair string) {
	said := strings.ToLower(out)
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return "it is not installed", "install Docker Engine: https://docs.docker.com/engine/install/"
	case strings.Contains(said, "permission denied"):
		return "it runs, and this user may not talk to it", "sudo usermod -aG docker $USER, then sign out and in again: https://docs.docker.com/engine/install/linux-postinstall/"
	case strings.Contains(said, "cannot connect") || strings.Contains(said, "daemon running") || strings.Contains(said, "failed to connect"):
		return "it is installed and does not run", "sudo systemctl start docker, or start Docker Desktop"
	default:
		return "it does not answer: " + short(out, err), "run `docker version` and repair what it says"
	}
}

func (h Host) network(ctx context.Context) Finding {
	silent := []string{}
	for _, server := range h.Missing {
		if h.Answers(ctx, server) != nil {
			silent = append(silent, server)
		}
	}
	if len(silent) > 0 {
		return Finding{
			"network", Fault, "no answer from " + strings.Join(silent, ", ") + ", where some downloads are",
			"check the connection; behind a proxy, set HTTPS_PROXY",
		}
	}
	return Finding{Name: "network", State: Fine, Says: strings.Join(h.Missing, ", ") + " answered; some downloads are still to come"}
}

func (h Host) container(ctx context.Context) Finding {
	if err := h.Container(ctx, h.Cache, false); err != nil {
		return Finding{"container", Fault, "none works: " + err.Error(), "repair what Docker says here; Docker must be allowed to read " + h.Cache}
	}
	return Finding{Name: "container", State: Fine, Says: "one started from the pinned image, without network, and read a file of this computer"}
}

func (h Host) workspace(ctx context.Context) Finding {
	if err := h.Container(ctx, h.Cache, true); err != nil {
		return Finding{"workspace", Fault, "a container cannot write files for your user: " + err.Error(), "run Docker in its usual mode, neither rootless nor with user namespaces"}
	}
	return Finding{Name: "workspace", State: Fine, Says: "a container wrote a file that belongs to your user"}
}

func (h Host) quiet(ctx context.Context) []Finding {
	now, err := h.Load(ctx)
	if err != nil {
		return []Finding{{"waiting time", Fault, err.Error(), "record on another computer; everything without a model still works here"}}
	}
	waits := Finding{Name: "waiting time", State: Fine, Says: "a container can say how long it waited for a processor"}
	load := Finding{Name: "load", State: Fine, Says: fmt.Sprintf("%.0f%% busy, and a round of sessions starts below %.0f%%", now.BusyPct, now.LimitPct)}
	if !now.Quiet() {
		load.State = Note
		load.Repair = "close other programs, wait a minute and look again; times from a busy computer are left out"
	}
	return []Finding{waits, load}
}

func (h Host) signIn() Finding {
	f := Finding{Name: "sign-in", State: Fine}
	set := []string{}
	for _, name := range []string{h.Licence, h.Key} {
		value, _ := h.Lookup(name)
		if value == "" {
			continue
		}
		if strings.IndexFunc(value, unicode.IsSpace) >= 0 {
			f.State, f.Says, f.Repair = Fault, name+" holds a space or a line break, so it was not copied as a whole", "copy it again, in one line"
			return f
		}
		set = append(set, name)
	}
	switch {
	case len(set) == 0:
		f.State, f.Says = Note, "neither "+h.Licence+" nor "+h.Key+" is set in this terminal"
		f.Repair = "for a Claude licence, run `claude setup-token`, then `read -rs " + h.Licence + " && export " + h.Licence + "` and paste the token; so it stands in no file and in no history"
	case len(set) == 2:
		f.Says = "both are set; the licence is used unless you add --api-key"
	default:
		f.Says = set[0] + " is set; only a session can show whether it is valid and has room"
	}
	return f
}

func containers(n int) string {
	if n == 1 {
		return "one container"
	}
	return fmt.Sprintf("%d containers", n)
}

func size(bytes int64) string {
	if bytes < 10*gigabyte && bytes%gigabyte != 0 {
		return fmt.Sprintf("%.1f GB", float64(bytes)/gigabyte)
	}
	return fmt.Sprintf("%d GB", bytes/gigabyte)
}

func decimal(bytes int64) string {
	return fmt.Sprintf("%.1f GB", math.Ceil(float64(bytes)/hundredMegabytes)/10)
}

func short(out string, err error) string {
	const most = 200
	text := strings.Join(strings.Fields(out), " ")
	if text == "" {
		text = err.Error()
	}
	return text[:min(len(text), most)]
}

// Count returns how many findings have a state.
func Count(found []Finding, state State) int {
	return len(slices.DeleteFunc(slices.Clone(found), func(f Finding) bool { return f.State != state }))
}

// Print writes the findings under a title, one line for each and one more for its repair.
func Print(out io.Writer, title string, found []Finding) {
	fmt.Fprintf(out, "%s\n\n", title)
	for _, f := range found {
		fmt.Fprintf(out, "  %-6s %-13s %s\n", f.State, f.Name, f.Says)
		if f.Repair != "" {
			fmt.Fprintf(out, "  %-6s %-13s repair: %s\n", "", "", f.Repair)
		}
	}
	fmt.Fprintln(out)
}
