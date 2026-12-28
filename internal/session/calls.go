package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/usage"
)

// Calls counts the commands that ran a program, and those of them that asked for more than its help or its version.
type Calls struct {
	All  int `json:"all"`
	Used int `json:"used"`
}

func (p *Plan) arm(name string) Arm {
	if at := slices.IndexFunc(p.Arms, func(a Arm) bool { return a.Name == name }); at >= 0 {
		return p.Arms[at]
	}
	return Arm{}
}

func (a Arm) calls(commands []string) *Calls {
	if a.Program == "" {
		return nil
	}
	out := &Calls{}
	for _, command := range commands {
		all, used := usage.Calls(command, a.Program, a.ExternalDiff)
		out.All, out.Used = out.All+all, out.Used+used
	}
	return out
}

func (c *Calls) served(program string, trace *Trace) {
	if c == nil || trace == nil {
		return
	}
	for _, use := range trace.Tools {
		if strings.HasPrefix(use.Name, "mcp__"+program+"__") {
			c.All, c.Used = c.All+1, c.Used+1
		}
	}
}

func (row *Row) used() int {
	if row.Program == nil {
		return 0
	}
	return row.Program.Used
}

func (a Arm) ran(rows []Row) string {
	if a.Program == "" {
		return ""
	}
	all, used := 0, 0
	for i := range rows {
		if row := &rows[i]; row.Arm == a.Name && row.Program != nil {
			all, used = all+min(1, row.Program.All), used+min(1, row.Program.Used)
		}
	}
	return fmt.Sprintf(": %s ran in %d sessions, and in %d of them for more than its help or its version", a.Program, all, used)
}
