package session

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
)

func (r *Recording) relabel(work []Task) {
	styles := map[string]string{}
	for _, task := range work {
		for _, one := range task.Requests {
			sum := sha256.Sum256([]byte(strings.TrimSpace(one.Text)))
			styles[task.ID+"/"+hex.EncodeToString(sum[:])] = one.Style
		}
	}
	for i := range r.Sessions {
		row := &r.Sessions[i]
		if row.Request == nil {
			continue
		}
		if style, ok := styles[row.Task+"/"+row.Request.SHA256]; ok && style != row.Request.Style {
			asked := *row.Request
			asked.Style, row.Request = style, &asked
		}
	}
	for i := range r.Tasks {
		told := &r.Tasks[i]
		told.Value.Requests = slices.Clone(told.Value.Requests)
		for n, one := range told.Value.Requests {
			sum := sha256.Sum256([]byte(strings.TrimSpace(one.Text)))
			if style, ok := styles[told.Key+"/"+hex.EncodeToString(sum[:])]; ok {
				told.Value.Requests[n].Style = style
			}
		}
	}
}
