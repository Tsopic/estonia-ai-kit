package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

const infList = "/inf14/client/declarations/"

type infPortal struct {
	client *Client
	form   INF14
}

func (p infPortal) listPath() string { return infList + p.form.Year }
func sameINFOrigin(a, b *url.URL) bool {
	return a.User == nil && a.Scheme == b.Scheme && strings.TrimSuffix(a.Host, ":443") == strings.TrimSuffix(b.Host, ":443") && a.RawPath == "" && a.Fragment == ""
}

// Only the declaration list may need an SSO round trip. Never replay a
// multipart upload or a confirmation against a redirect target.
func (p infPortal) request(path string, body *bytes.Buffer, contentType string) ([]byte, error) {
	s := p.client.session
	if s == nil || s.PrincipalID <= 0 || s.CompanyCode != p.form.Company || !companyPattern.MatchString(p.form.Company) || !inf14Year(p.form.Year) {
		return nil, errors.New("use emta login --company for the requested company")
	}
	method := http.MethodGet
	var data io.Reader
	if body != nil {
		method = http.MethodPost
		data = body
	}
	req, e := http.NewRequest(method, baseURL+path, data)
	if e != nil {
		return nil, errors.New("invalid INF14 request")
	}
	req.Header.Set("Accept-Language", "en")
	req.Header.Set("Accept", "text/html")
	if body != nil {
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Origin", baseURL)
		req.Header.Set("Referer", baseURL+p.listPath())
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	}
	c := *s.Client
	c.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if method == http.MethodGet && path == p.listPath() && len(via) < 10 && sameINFOrigin(r.URL, req.URL) {
			switch r.URL.Path {
			case "/v1/authorize", strings.TrimSuffix(infList, "/"), path:
				return nil
			}
		}
		return http.ErrUseLastResponse
	}
	resp, e := c.Do(req)
	if e != nil {
		return nil, errors.New("e-MTA INF14 request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Request.URL.Path != req.URL.Path {
		return nil, fmt.Errorf("unexpected e-MTA INF14 response (HTTP %d). Check login and permissions", resp.StatusCode)
	}
	media, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	expected := "text/html"
	if body != nil {
		expected = "application/json"
	} else if strings.HasSuffix(path, "/view/export") {
		expected = "text/xml"
	}
	if media != expected {
		return nil, errors.New("unexpected e-MTA INF14 content type")
	}
	const max = 8 << 20
	b, e := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if e != nil || len(b) > max {
		return nil, errors.New("cannot read INF14 response")
	}
	return b, nil
}

func infNodes(doc *html.Node, tag, key, value string) []*html.Node {
	var result []*html.Node
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.Data == tag && (key == "" || attribute(n, key) == value) {
			result = append(result, n)
		}
	}
	return result
}
func infOne(doc *html.Node, tag, key, value string) *html.Node {
	nodes := infNodes(doc, tag, key, value)
	if len(nodes) != 1 {
		return nil
	}
	return nodes[0]
}
func infAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

func (p infPortal) page(path string) (*html.Node, error) {
	b, e := p.request(path, nil, "")
	if e != nil {
		return nil, e
	}
	doc, e := html.Parse(bytes.NewReader(b))
	if e != nil {
		return nil, errors.New("invalid INF14 HTML")
	}
	parties := 0
	for _, n := range infNodes(doc, "span", "class", "header__label") {
		if nodeText(n) != "Represented person" {
			continue
		}
		name := nextElement(n)
		if name == nil || name.Data != "div" || nodeText(name) == "" {
			return nil, errors.New("missing INF14 party")
		}
		code := nextElement(name)
		if code == nil || code.Data != "div" || nodeText(code) != p.form.Company {
			return nil, errors.New("incorrect INF14 company")
		}
		parties++
	}
	if parties != 1 {
		return nil, errors.New("unverified INF14 company")
	}
	return doc, nil
}

func (p infPortal) list() (*html.Node, []*html.Node, error) {
	doc, e := p.page(p.listPath())
	if e != nil {
		return nil, nil, e
	}
	invalid := errors.New("unrecognized INF14 declaration list")
	title := infOne(doc, "h1", "", "")
	year := infOne(doc, "select", "id", "yearSelect")
	table := infOne(doc, "table", "class", "table content-table")
	if title == nil || nodeText(title) != "INF14" || year == nil || table == nil {
		return nil, nil, invalid
	}
	selected := 0
	for _, o := range infNodes(year, "option", "", "") {
		if infAttr(o, "selected") {
			selected++
			if attribute(o, "value") != p.form.Year || nodeText(o) != p.form.Year {
				return nil, nil, invalid
			}
		}
	}
	var heads []string
	for _, n := range infNodes(table, "th", "", "") {
		heads = append(heads, nodeText(n))
	}
	if selected != 1 || !slices.Equal(heads, []string{"Reg code", "Due date", "Registration date", "Year", "Quarter", "Information", "Status", "", ""}) {
		return nil, nil, invalid
	}
	rows := infNodes(table, "tr", "", "")
	var data []*html.Node
	empty := false
	for _, row := range rows {
		cells := infNodes(row, "td", "", "")
		if len(cells) == 0 && len(infNodes(row, "th", "", "")) == 9 {
			continue
		}
		if len(cells) == 1 && nodeText(cells[0]) == "No records" && attribute(cells[0], "colspan") == "8" && !empty {
			empty = true
			continue
		}
		if len(cells) != 9 || nodeText(cells[3]) != p.form.Year {
			return nil, nil, invalid
		}
		data = append(data, row)
	}
	if empty != (len(data) == 0) {
		return nil, nil, invalid
	}
	return doc, data, nil
}

func (p infPortal) upload(xml []byte) error {
	f, e := ParseINF14(xml, p.form.Company, p.form.Year)
	if e != nil || f != p.form {
		return errors.New("invalid INF14 import")
	}
	doc, rows, e := p.list()
	if e != nil {
		return e
	}
	if len(rows) > 0 {
		return errors.New("existing INF14 declaration or draft. No import performed")
	}
	form := infOne(doc, "form", "id", "newDeclarationFormFromXml")
	btn := infOne(doc, "button", "id", "addNewDeclarationFromXml")
	if form == nil || attribute(form, "method") != "post" || attribute(form, "enctype") != "multipart/form-data" || infOne(form, "input", "type", "file") == nil || btn == nil || infAttr(btn, "disabled") || attribute(btn, "data-target") != "#import-xml" {
		return errors.New("INF14 upload unavailable")
	}
	imports := 0
	for _, n := range infNodes(doc, "script", "", "") {
		if n.FirstChild != nil && strings.Contains(n.FirstChild.Data, "$('#import-xml').dataImport('doXmlImport', thTexts)") {
			imports++
		}
	}
	if imports != 1 {
		return errors.New("unexpected INF14 upload action")
	}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, e := writer.CreateFormFile("0", "inf14.xml")
	if e != nil {
		return e
	}
	if _, e = part.Write(xml); e != nil {
		return e
	}
	if e = writer.Close(); e != nil {
		return e
	}
	b, e := p.request(p.listPath()+"?doXmlImport", &buf, writer.FormDataContentType())
	if e != nil {
		return fmt.Errorf("INF14 import outcome unknown. Check status before retrying: %w", e)
	}
	var reply struct {
		OK   *bool
		Data json.RawMessage
	}
	if json.Unmarshal(b, &reply) != nil || reply.OK == nil {
		return errors.New("unclear INF14 import result. Check status before retrying")
	}
	if !*reply.OK {
		return errors.New("e-MTA rejected the INF14 import. Check status and source XML")
	}
	if string(reply.Data) != "null" {
		return errors.New("e-MTA returned an INF14 import notice. Check the draft before proceeding")
	}
	return nil
}
