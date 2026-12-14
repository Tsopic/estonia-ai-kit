package api

import (
	"errors"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Read only the represented party block. The portal also shows the signed-in
// user's name and code in a separate header item.
type portalIdentity struct {
	name, code, currency, year, month, status string
}

func nextElement(n *html.Node) *html.Node {
	for n = n.NextSibling; n != nil; n = n.NextSibling {
		if n.Type == html.ElementNode {
			return n
		}
	}
	return nil
}

func readIdentity(body string) (portalIdentity, error) {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return portalIdentity{}, errors.New("invalid TSD page")
	}
	var id portalIdentity
	seen := make(map[string]bool)
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "span" {
			continue
		}
		switch key := attribute(n, "id"); key {
		case "declarationYear", "declarationMonth", "declarationStatus":
			if seen[key] {
				return portalIdentity{}, errors.New("ambiguous TSD period or status")
			}
			seen[key] = true
			switch key {
			case "declarationYear":
				id.year = nodeText(n)
			case "declarationMonth":
				id.month = nodeText(n)
			case "declarationStatus":
				id.status = nodeText(n)
			}
		}
		switch nodeText(n) {
		case "Esindatav", "Person represented":
			name := nextElement(n)
			if name == nil || name.Data != "div" {
				continue
			}
			if seen["party"] {
				return portalIdentity{}, errors.New("ambiguous represented party")
			}
			seen["party"] = true
			id.name = nodeText(name)
			if code := nextElement(name); code != nil && code.Data == "div" {
				id.code = nodeText(code)
			}
		case "Valuuta:", "Currency:":
			if currency := nextElement(n); currency != nil && currency.Data == "span" {
				if seen["currency"] {
					return portalIdentity{}, errors.New("ambiguous TSD currency")
				}
				seen["currency"] = true
				id.currency = nodeText(currency)
			}
		}
	}
	return id, nil
}

var companyPattern = regexp.MustCompile("^[0-9]{8}$")

func (id portalIdentity) displayName() string {
	if id.name != "" && companyPattern.MatchString(id.code) {
		return id.name + " (" + id.code + ")"
	}
	return id.name
}

func (id portalIdentity) checkCompany(want string) error {
	if want != "" && (!companyPattern.MatchString(want) || id.code != want || id.name == "") {
		return errors.New("represented company missing or different from requested registry code")
	}
	return nil
}

func (id portalIdentity) checkForm() error {
	if id.name == "" || id.code == "" || id.year == "" || id.month == "" || id.status == "" || id.currency != "EUR" {
		return errors.New("incomplete or unsupported declaration identity, period, status or currency")
	}
	return nil
}
