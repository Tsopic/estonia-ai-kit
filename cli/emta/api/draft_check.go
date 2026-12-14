package api

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// Run the portal's "Update and check" operation only. Build its URL and
// parameters here. Never forward a submit button, arbitrary action or redirect.
func (c *Client) checkDraft(r *DividendCorrection) error {
	body, err := c.draftPage(r, "summary")
	if err != nil {
		return err
	}
	path := r.path("summary") + "check"
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return err
	}
	button := nodeWithID(doc, "summaryCheckDeclaration")
	f := nodeWithID(doc, "linkSubmitForm")
	if f == nil || f.Data != "form" || button == nil || button.Data != "button" || nodeText(button) != "Uuenda ja kontrolli" || !bytes.Contains(bytes.ReplaceAll(body, []byte(`\/`), []byte("/")), []byte(`"`+path+`"`)) {
		return errors.New("e-MTA draft check unavailable")
	}
	field := oneNode(f, func(n *html.Node) bool {
		return n.Data == "input" && attribute(n, "type") == "hidden" && attribute(n, "name") == "_csrf"
	})
	if field == nil || attribute(field, "value") == "" {
		return errors.New("draft check token missing")
	}
	data := url.Values{"_csrf": {attribute(field, "value")}, "lang": {"EST"}, "repost": {"FALSE"}}
	req, err := http.NewRequest(http.MethodPost, baseURL+path, strings.NewReader(data.Encode()))
	if err != nil {
		return errors.New("cannot prepare draft check")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", baseURL+r.path("summary"))
	req.Header.Set("Origin", baseURL)
	resp, err := c.doAuthenticated(req)
	if err != nil {
		return errors.New("uncertain draft check, inspect e-MTA")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusSeeOther {
		return fmt.Errorf("draft check returned HTTP %d", resp.StatusCode)
	}
	loc, err := resp.Location()
	if err != nil || loc.User != nil || loc.Scheme+"://"+loc.Host != baseURL || loc.RawPath != "" || loc.Path != r.path("summary") || loc.Fragment != "" {
		return errors.New("unexpected draft check redirect. Inspect the draft in e-MTA")
	}
	q, err := url.ParseQuery(loc.RawQuery)
	if err != nil || len(q) != 0 && (len(q) != 1 || len(q["modifying"]) != 1) {
		return errors.New("unexpected draft check redirect. Inspect the draft in e-MTA")
	}
	return nil
}

func checkNotices(body []byte, summary bool) error {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return err
	}
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && (class(n, "alert-danger") || class(n, "bs-callout-danger") || summary && (class(n, "alert-warning") || class(n, "bs-callout-warning"))) && nodeText(n) != "" {
			return errors.New("portal reports a validation error or warning. Review the unsubmitted draft in e-MTA")
		}
	}
	return nil
}

func (c *Client) finishDraft(r *DividendCorrection, s *TSDSummary, annex [][]string, clearEmpty bool) (*DividendCorrection, error) {
	if err := c.verifyDraft(r, s); err != nil {
		return nil, fmt.Errorf("draft requires review before checking: %w", err)
	}
	after, err := c.GetAnnex(r.DraftID, "annex7")
	if err != nil {
		return nil, err
	}
	if err = removedFromSeven(annex, after); err != nil {
		return nil, err
	}
	if err = c.checkDraft(r); err != nil {
		return nil, err
	}
	if clearEmpty {
		b, e := c.draftPage(r, "inf1")
		if e != nil {
			return nil, e
		}
		if bytes.Contains(b, []byte("INF1.1E")) {
			id, e := emptyINF1(b)
			if e != nil {
				return nil, e
			}
			if e = c.draftChange(r, "empty-inf1", id, nil); e != nil {
				return nil, fmt.Errorf("check empty INF 1 in draft: %w", e)
			}
			if e = c.checkDraft(r); e != nil {
				return nil, e
			}
		}
	}
	if err = c.verifyDraft(r, s); err != nil {
		return nil, fmt.Errorf("draft verification failed: %w", err)
	}
	for _, section := range []string{"summary", "appendix7", "inf1"} {
		b, e := c.draftPage(r, section)
		if e != nil {
			return nil, e
		}
		if e = checkNotices(b, section == "summary"); e != nil {
			return nil, fmt.Errorf("%s: %w", section, e)
		}
	}
	// Validation can recalculate balances that do not appear in the summary.
	after, err = c.GetAnnex(r.DraftID, "annex7")
	if err != nil {
		return nil, err
	}
	if err = removedFromSeven(annex, after); err != nil {
		return nil, err
	}
	r.State = "draft_verified_not_submitted"
	return r, nil
}

// Some portal versions retain an empty INF 1 after removing its only row.
// Clear that draft form only when the portal rejects it as inconsistent.
func emptyINF1(b []byte) (string, error) {
	f, id, err := draftForm(b, "inf1-form")
	if err != nil {
		return "", err
	}
	button := nodeWithID(f, "deleteAppendix")
	table := nodeWithID(f, "Inf1Table1")
	if table == nil || button == nil || button.Data != "button" || attribute(button, "name") != "doDelete" || nodeText(button) != "Kustuta INF1" {
		return "", errors.New("cannot identify empty INF 1 form")
	}
	var total, share, template bool
	for n := range f.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "tbody" && class(n, "group") {
			if !class(n, "template") {
				return "", errors.New("refusing to clear populated INF 1")
			}
			template = true
		}
		if n.Data == "li" && class(n.Parent, "pagination") && !class(n, "disabled") && !(class(n, "active") && nodeText(n) == "1") {
			return "", errors.New("multiple INF 1 pages")
		}
		if n.Data == "input" {
			switch attribute(n, "name") {
			case "c13075_KpTmKokku":
				v, e := dividendCents(attribute(n, "value"))
				if e != nil || v != 0 || total || !hasAttr(n, "value") {
					return "", errors.New("unexpected INF 1 total")
				}
				total = true
			case "c13080_Osatahtsus":
				if attribute(n, "value") != "" || share || !hasAttr(n, "value") {
					return "", errors.New("unexpected INF 1 share")
				}
				share = true
			}
		}
	}
	if !total || !share || !template {
		return "", errors.New("unsupported empty INF 1 layout")
	}
	return id, nil
}
