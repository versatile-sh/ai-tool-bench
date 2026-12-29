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
	noLicence      = "comes from a project without a permissive licence"
	textWithheld   = "the text is withheld"
)

var (
	address      = regexp.MustCompile(`([A-Za-z0-9](?:[A-Za-z0-9._%+-]*[A-Za-z0-9])?)@((?:[A-Za-z0-9-]+\.)+[A-Za-z]{2,})`)
	nobodysNames = []string{"contact", "info", "support", "security", "git", "noreply", "no-reply"}
	exampleHosts = []string{"example.com", "example.net", "example.org", "example", "test", "invalid", "localhost"}
)

func namesAPerson(text string) bool {
	for _, found := range address.FindAllStringSubmatch(text, -1) {
		if somebody(found[1], found[2]) {
			return true
		}
	}
	return namesAPersonInPieces(text)
}

func somebody(name, domain string) bool {
	name, domain = strings.ToLower(name), strings.ToLower(domain)
	invented := slices.ContainsFunc(exampleHosts, func(host string) bool { return domain == host || strings.HasSuffix(domain, "."+host) })
	return !invented && domain != "users.noreply.github.com" && !slices.Contains(nobodysNames, name)
}

func (a *auditor) withheldText(shown node) *published {
	if shown.has("file") {
		a.report.differ("%s: a withheld text names a file", shown.at("file").path)
	}
	why := holdsAnAddress
	if a.closed && shown.at("withheld").text() != holdsAnAddress {
		why = noLicence
	}
	a.report.text(shown.at("withheld"), why)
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
