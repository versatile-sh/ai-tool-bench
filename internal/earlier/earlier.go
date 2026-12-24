// Package earlier reads the session that a person had before a measured one, and draws where in it a job finds what it needs.
package earlier

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	// File has the earlier session of a job, in the folder of the job.
	File = "earlier.toml"
	// Requests is how many requests every earlier session has, so each job has the same three places.
	Requests = 3
	// Nothing is the group of the jobs that need nothing from the earlier session.
	Nothing = "nothing"
)

// Talk is an earlier session: what one person asked, in this order.
type Talk struct {
	// Place is the number of the request with what the job needs, as Places drew it; zero when it needs nothing.
	Place int `toml:"place"`
	// Said are words of that request that stand nowhere else, neither in the project nor in the request of the job.
	Said []string `toml:"said"`
	// Found are words that must be in the answer to that request, or the recorded session does not count.
	Found []string `toml:"found"`
	// Changes are the files that the earlier session may change; with another one it does not count.
	Changes []string `toml:"changes"`
	// Wrote are words that must be in what it changed.
	Wrote []string `toml:"wrote"`
	Asked []Asked  `toml:"request"`
}

// Asked is one request of the person.
type Asked struct {
	Text string `toml:"text"`
}

// Load reads the earlier session of the job in dir and refuses one that is vague.
func Load(dir, group string) (*Talk, error) {
	path, t := filepath.Join(dir, File), &Talk{}
	meta, err := toml.DecodeFile(path, t)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if extra := meta.Undecoded(); len(extra) > 0 {
		return nil, fmt.Errorf("%s: unknown field %s", path, extra[0])
	}
	if err := t.validate(group); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

func (t *Talk) validate(group string) error {
	if len(t.Asked) != Requests || slices.ContainsFunc(t.Asked, func(a Asked) bool { return strings.TrimSpace(a.Text) == "" }) {
		return fmt.Errorf("an earlier session has %d requests", Requests)
	}
	needs := len(t.Said)+len(t.Found) > 0
	if needs == (group == Nothing) || (t.Place == 0) == needs || t.Place < 0 || t.Place > Requests {
		return errors.New("place, with said or found, belongs to every job that needs something from before, and to no other")
	}
	for i, a := range t.Asked {
		for _, words := range t.Said {
			if strings.Contains(a.Text, words) != (i+1 == t.Place) {
				return fmt.Errorf("%q must stand in request %d and in no other", words, t.Place)
			}
		}
	}
	if len(t.Wrote) > 0 && len(t.Changes) == 0 {
		return errors.New("wrote needs changes, the files in which the earlier session may write")
	}
	return nil
}

// Places draws for each job of a group the request that has what the job needs. Every place comes up before one comes twice.
func Places(seed, group string, jobs []string) map[string]int {
	places := []string{}
	for i := range Requests {
		places = append(places, fmt.Sprint(i+1))
	}
	out := map[string]int{}
	order := shuffled(seed+"\n"+group+"\nplace\n", places)
	for i, job := range shuffled(seed+"\n"+group+"\njob\n", jobs) {
		out[job] = int(order[i%Requests][0] - '0')
	}
	return out
}

func shuffled(seed string, names []string) []string {
	sum := func(name string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(seed+name))) }
	return slices.SortedFunc(slices.Values(names), func(a, b string) int { return cmp.Compare(sum(a), sum(b)) })
}
