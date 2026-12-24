package audit

import (
	"encoding/hex"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	holdsAnAddress = "holds the e-mail address of a person"
	textWithheld   = "the text is withheld, because it " + holdsAnAddress
)

var (
	address      = regexp.MustCompile(`([A-Za-z0-9](?:[A-Za-z0-9._%+-]*[A-Za-z0-9])?)@((?:[A-Za-z0-9-]+\.)+[A-Za-z]{2,})`)
	nobodysNames = []string{"contact", "info", "support", "security", "git", "noreply", "no-reply"}
	exampleHosts = []string{"example.com", "example.net", "example.org", "example", "test", "invalid", "localhost"}
)

func namesAPerson(text string) bool {
	for _, found := range address.FindAllStringSubmatch(text, -1) {
		name, domain := strings.ToLower(found[1]), strings.ToLower(found[2])
		invented := slices.ContainsFunc(exampleHosts, func(host string) bool { return domain == host || strings.HasSuffix(domain, "."+host) })
		if !invented && domain != "users.noreply.github.com" && !slices.Contains(nobodysNames, name) {
			return true
		}
	}
	return false
}

func (a *auditor) withheldText(shown node) *published {
	if shown.has("file") {
		a.report.differ("%s: a withheld text names a file", shown.at("file").path)
	}
	a.report.text(shown.at("withheld"), holdsAnAddress)
	digest := shown.at("sha256").text()
	sum, err := hex.DecodeString(digest)
	a.report.verify(err == nil && len(sum) == 32, shown.at("sha256").path, strconv.Quote(digest), "64 hex characters")
	characters := shown.at("characters")
	count := characters.number()
	a.report.verify(count != nil && *count > 0 && *count == float64(int64(*count)), characters.path, show(characters.value), "a number of characters")
	characters.seen[characters.path] = true
	return &published{cut: true, withheld: true}
}

func (t published) whyNotAll() string {
	if t.withheld {
		return textWithheld
	}
	return cutShort
}
