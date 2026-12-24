package questions

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Print writes the questions as the items of a case file.
func Print(out io.Writer, all []Question) error {
	for _, q := range all {
		var files []string
		for _, a := range q.Answers {
			if quoted := "'" + a.File + "'"; !slices.Contains(files, quoted) {
				files = append(files, quoted)
			}
		}
		if _, err := fmt.Fprintf(out, "\n[[items]]\nid = %q\nfamily = %q\ngroup = %q\nrepo = %q\nquestion = %q\nlookup = %q\nsearch = %q\nfiles = %q\n%s%s",
			q.ID, q.Repository, q.Group, q.Repository, q.Text, q.Lookup, strings.Join(q.Search, " "), strings.Join(files, " "), listing("answers", q.Answers), listing("neutral", q.Neutral)); err != nil {
			return err
		}
	}
	return nil
}

func listing(name string, places []Place) string {
	if len(places) == 0 {
		return ""
	}
	out := name + " = [\n"
	for _, p := range places {
		lines := make([]string, len(p.Lines))
		for i, line := range p.Lines {
			lines[i] = strconv.Quote(strconv.Itoa(line))
		}
		out += fmt.Sprintf("  {file = %q, line = [%s]", p.File, strings.Join(lines, ", "))
		if p.Name != "" {
			out += fmt.Sprintf(", name = %q", p.Name)
		}
		out += "},\n"
	}
	return out + "]\n"
}
