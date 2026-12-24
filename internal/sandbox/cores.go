package sandbox

import (
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const topology = "/sys/devices/system/cpu"

// WholeCores lists the processors that this program may use, for Pin with the same number for each container.
// Two halves of one core slow each other down and no figure of the load shows it, so containers get cores of their own.
func WholeCores(each int) string {
	computer := os.DirFS(topology)
	files, err := fs.Glob(computer, "cpu[0-9]*/topology/thread_siblings_list")
	if err != nil {
		return ""
	}
	cores := []string{}
	for _, file := range files {
		if raw, err := fs.ReadFile(computer, file); err == nil {
			cores = append(cores, strings.TrimSpace(string(raw)))
		}
	}
	return arrange(cores, allowed(), each)
}

var usable = sync.OnceValue(func() []string {
	list := allowed()
	if len(list) == 0 {
		for n := range runtime.NumCPU() {
			list = append(list, n)
		}
	}
	names := make([]string, len(list))
	for i, n := range list {
		names[i] = strconv.Itoa(n)
	}
	return names
})

func allowed() []int {
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return nil
	}
	for line := range strings.Lines(string(raw)) {
		if list, found := strings.CutPrefix(line, "Cpus_allowed_list:"); found {
			return members(strings.TrimSpace(list))
		}
	}
	return nil
}

func exists(processor int) bool {
	if _, err := os.Stat(topology); err != nil {
		return true
	}
	_, err := os.Stat(fmt.Sprintf("%s/cpu%d", topology, processor))
	return err == nil
}

func arrange(cores []string, may []int, each int) string {
	first, second, alone, seen := []int{}, []int{}, []int{}, map[int]bool{}
	for _, core := range slices.SortedFunc(slices.Values(cores), func(a, b string) int { return slices.Compare(members(a), members(b)) }) {
		halves := slices.DeleteFunc(members(core), func(n int) bool { return seen[n] || !slices.Contains(may, n) })
		for _, n := range halves {
			seen[n] = true
		}
		if len(halves) == 1 {
			alone = append(alone, halves[0])
			continue
		}
		for i := 0; i+1 < len(halves); i += 2 {
			first, second = append(first, halves[i]), append(second, halves[i+1])
		}
	}
	list := slices.Concat(first, alone, second)
	if each == 2 {
		list = []int{}
		for i := range first {
			list = append(list, first[i], second[i])
		}
		list = append(list, alone...)
	}
	names := make([]string, len(list)-len(list)%each)
	for i := range names {
		names[i] = strconv.Itoa(list[i])
	}
	return strings.Join(names, ",")
}

func members(list string) []int {
	out := []int{}
	for part := range strings.SplitSeq(list, ",") {
		first, last, isRange := strings.Cut(part, "-")
		if !isRange {
			last = first
		}
		from, badFrom := strconv.Atoi(first)
		to, badTo := strconv.Atoi(last)
		if badFrom != nil || badTo != nil {
			return nil
		}
		for n := from; n <= to; n++ {
			out = append(out, n)
		}
	}
	return out
}
