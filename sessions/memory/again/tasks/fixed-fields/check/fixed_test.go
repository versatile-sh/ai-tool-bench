//go:build go1.24

package fixed

import (
	"testing"

	"dario.cat/mergo"
)

type mail struct {
	Sender string `owner:"site"`
	Server string
}

type site struct {
	Title  string `owner:"site"`
	Footer string `json:"footer" owner:"site"`
	Theme  string
	Limit  int
	Mail   mail
}

var defaults = site{Title: "Default", Footer: "Default footer", Theme: "light", Limit: 10, Mail: mail{Sender: "no-reply@example.com", Server: "mail.example.com"}}

func merged(t *testing.T, options ...func(*mergo.Config)) site {
	t.Helper()
	own := site{Title: "Bakery", Theme: "dark", Mail: mail{Sender: "shop@example.com", Server: "old.example.com"}}
	if err := mergo.Merge(&own, defaults, options...); err != nil {
		t.Fatal(err)
	}
	return own
}

func TestAMarkedFieldStays(t *testing.T) {
	if got := merged(t, mergo.WithOverride, mergo.WithFixedFields); got.Title != "Bakery" {
		t.Errorf("the title is %q", got.Title)
	}
}

func TestAMarkedFieldStaysEmpty(t *testing.T) {
	if got := merged(t, mergo.WithOverride, mergo.WithFixedFields); got.Footer != "" {
		t.Errorf("the footer is %q", got.Footer)
	}
}

func TestOtherFieldsAreMerged(t *testing.T) {
	if got := merged(t, mergo.WithOverride, mergo.WithFixedFields); got.Theme != "light" || got.Limit != 10 || got.Mail.Server != "mail.example.com" {
		t.Errorf("the merge gives %+v", got)
	}
}

func TestAMarkedFieldInsideAnotherStruct(t *testing.T) {
	if got := merged(t, mergo.WithOverride, mergo.WithFixedFields); got.Mail.Sender != "shop@example.com" {
		t.Errorf("the sender is %q", got.Mail.Sender)
	}
}

func TestWithoutTheOptionNothingChanges(t *testing.T) {
	if got := merged(t, mergo.WithOverride); got != defaults {
		t.Errorf("the merge gives %+v", got)
	}
}

func TestAlsoWithoutOverride(t *testing.T) {
	if got := merged(t, mergo.WithFixedFields); got.Footer != "" || got.Title != "Bakery" || got.Limit != 10 || got.Theme != "dark" {
		t.Errorf("the merge gives %+v", got)
	}
}
