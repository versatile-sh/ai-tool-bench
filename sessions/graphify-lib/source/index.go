package source

import (
	"iter"
	"maps"
	"slices"
	"strings"
)

type links map[string]map[string]bool

func (l links) add(from, to string) {
	if l[from] == nil {
		l[from] = map[string]bool{}
	}
	l[from][to] = true
}

// Index is what a plain text search knows about the names of a code base.
type Index struct {
	// Words has every identifier, and Defined how many functions have a name.
	Words   map[string]bool
	Defined map[string]int
	// Functions has every function with its type, such as type.name.
	Functions            map[string]bool
	users, callers, uses links
}

// Index reads all names once, with the functions whose lines mention them.
func (t Text) Index() Index {
	out := Index{map[string]bool{}, map[string]int{}, map[string]bool{}, links{}, links{}, links{}}
	for _, lines := range t {
		for _, line := range lines {
			if name := Defined(line); name != "" {
				out.Defined[name]++
			}
		}
	}
	for file, lines := range t {
		around := t.Around(file)
		for i, line := range lines {
			if !Long(line) {
				out.read(line, around[i])
			}
		}
	}
	return out
}

func (x Index) read(line, user string) {
	own := Defined(line)
	if own != "" {
		x.Functions[user] = true
	}
	for word, called := range Identifiers(line) {
		x.Words[word] = true
		if user == "" || x.Defined[word] == 0 {
			continue
		}
		if word == own {
			own = ""
			continue
		}
		x.users.add(word, user)
		x.uses.add(user, word)
		if called {
			x.callers.add(word, user)
		}
	}
}

// Users has the functions that mention a name, in order.
func (x Index) Users(name string) []string { return slices.Sorted(maps.Keys(x.users[name])) }

// Uses has the functions, each with its type, whose name a function mentions.
func (x Index) Uses(user string) []string {
	var out []string
	for name := range x.Functions {
		if x.uses[user][Bare(name)] {
			out = append(out, name)
		}
	}
	return out
}

// Mentions reports whether the lines of a function have a name in them; the type of the function may be left out.
func (x Index) Mentions(user, name string) bool {
	if strings.Contains(user, ".") {
		return x.users[name][user]
	}
	for one := range x.users[name] {
		if Bare(one) == user {
			return true
		}
	}
	return false
}

// Ordinary reports whether a name is a common word or belongs to several functions, so that a mention alone means little.
func (x Index) Ordinary(name string) bool {
	plain := strings.Trim(name, "_")
	return x.Defined[name] > 1 || plain == "" || !strings.Contains(plain, "_") && strings.ToLower(plain[1:]) == plain[1:]
}

// Above has the functions that use one of the names, and those that use these as long as their names are not ordinary, with and without types.
func (x Index) Above(names []string, levels int) map[string]bool {
	seen, asked := map[string]bool{}, map[string]bool{}
	for ; levels > 0 && len(names) > 0; levels-- {
		var next []string
		for _, name := range names {
			if asked[name] {
				continue
			}
			asked[name] = true
			users := x.users[name]
			if x.Ordinary(name) {
				users = x.callers[name]
			}
			for user := range users {
				if seen[user] {
					continue
				}
				bare := Bare(user)
				seen[user], seen[bare] = true, true
				if !x.Ordinary(bare) {
					next = append(next, bare)
				}
			}
		}
		names = next
	}
	return seen
}

func opens(rest string) bool {
	rest = strings.TrimPrefix(rest, "::")
	if strings.HasPrefix(rest, "<") {
		_, rest, _ = strings.Cut(rest, ">")
	}
	return strings.HasPrefix(rest, "(")
}

func letter(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func digit(c byte) bool { return '0' <= c && c <= '9' }

// Identifiers walks over the names in a line and says whether each one is called there.
func Identifiers(line string) iter.Seq2[string, bool] {
	return func(yield func(string, bool) bool) {
		for i := 0; i < len(line); {
			start := i
			for i < len(line) && (letter(line[i]) || digit(line[i])) {
				i++
			}
			if i == start {
				i++
				continue
			}
			if letter(line[start]) && !yield(line[start:i], opens(line[i:])) {
				return
			}
		}
	}
}
