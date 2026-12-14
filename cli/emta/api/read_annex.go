package api

import (
	"bytes"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var declarationIDPattern = regexp.MustCompile("^[0-9]+$")
var annexPath = map[string]*regexp.Regexp{
	"annex7": regexp.MustCompile("^(?:annex|appendix|lisa)[-_/]?0?7/(?:summary/)?show/?$"),
	"inf1":   regexp.MustCompile("^inf[-_/]?0?1/(?:summary/)?show/?$"),
}

// Follow a unique read-only view advertised by the selected declaration.
// No guessed endpoints, cross-origin requests, forms or edit links.
func annexURL(body []byte, summaryURL, id, kind string) (string, error) {
	pattern, ok := annexPath[kind]
	if !ok || !declarationIDPattern.MatchString(id) {
		return "", errors.New("invalid annex or declaration ID")
	}
	page, _ := url.Parse(summaryURL)
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return "", errors.New("invalid declaration summary")
	}
	prefix := "/tsd2/client/declaration/" + id + "/"
	links := map[string]bool{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			u, err := page.Parse(attribute(n, "href"))
			if err == nil && u.User == nil && u.Scheme == page.Scheme && u.Host == page.Host && u.RawQuery == "" && u.RawPath == "" && strings.HasPrefix(u.Path, prefix) && pattern.MatchString(strings.ToLower(strings.TrimPrefix(u.Path, prefix))) {
				u.Fragment = ""
				links[u.String()] = true
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if len(links) == 1 {
		for link := range links {
			return link, nil
		}
	}
	return "", errors.New("no unique read-only annex link on the summary. Use --file with a saved HTML table or CSV")
}

func (c *Client) GetAnnex(id, kind string) ([][]string, error) {
	data, err := c.annexBody(id, kind)
	if err != nil {
		return nil, err
	}
	return ParseAnnex(data, kind)
}

func (c *Client) annexBody(id, kind string) ([]byte, error) {
	if !declarationIDPattern.MatchString(id) || annexPath[kind] == nil {
		return nil, errors.New("use a numeric declaration ID and a supported annex")
	}
	summary := baseURL + "/tsd2/client/declaration/" + id + "/summary/show/"
	body, err := c.doGet(summary)
	if err != nil {
		return nil, err
	}
	parent, err := readIdentity(string(body))
	if err != nil {
		return nil, err
	}
	if err := parent.checkCompany(c.session.CompanyCode); err != nil {
		return nil, err
	}
	if err := parent.checkForm(); err != nil {
		return nil, err
	}
	link, err := annexURL(body, summary, id, kind)
	if err != nil {
		return nil, err
	}
	data, err := c.doGet(link)
	if err != nil {
		return nil, err
	}
	child, err := readIdentity(string(data))
	if err != nil || child != parent {
		return nil, errors.New("annex identity, period, status or currency differs from summary")
	}
	return data, nil
}
