package main

import (
	"regexp"
	"strings"
)

const shortestName = 6

var (
	identifier = regexp.MustCompile(file + `|[A-Za-z_]\w{4,}`)
	method     = regexp.MustCompile(`\([*&]?(\w+)(?:\[\w+\])?\)\.(\w+)`)
	receiver   = regexp.MustCompile(`func \((?:\w+ )?[*&]?(\w+)(?:\[\w+\])?\) (\w+)`)
	generic    = regexp.MustCompile(`(\w)(?:::)?<(?:'?\w+(?:, ?)?)+>(\.|::)`)
	trait      = regexp.MustCompile(`<(\w+) as \w+>::`)
)

func correct(answer string, f Facts, known map[string]bool) string {
	answer = receiver.ReplaceAllString(method.ReplaceAllString(answer, "$1.$2"), "$1.$2")
	answer = trait.ReplaceAllString(generic.ReplaceAllString(answer, "$1$2"), "$1::")
	var names []string
	for _, one := range append([]Function{f.Target}, f.Need...) {
		for _, name := range []string{one.Name, one.Owner, one.Also} {
			if len(name) >= shortestName {
				names = append(names, name)
			}
		}
	}
	return identifier.ReplaceAllStringFunc(answer, func(word string) string {
		if known[word] || fileName.MatchString(word) {
			return word
		}
		for _, name := range names {
			if strings.EqualFold(word, name) || oneSlip(word, name) {
				return name
			}
		}
		return word
	})
}

func oneSlip(a, b string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if i == len(a) {
		return true
	}
	if len(a) < len(b) {
		return a[i:] == b[i+1:]
	}
	return a[i+1:] == b[i+1:] || i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && a[i+2:] == b[i+2:]
}
