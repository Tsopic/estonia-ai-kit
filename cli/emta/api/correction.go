package api

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// DividendCorrection is a local proposal or the result of a draft operation.
// It never contains recipient details or a task that can submit a return.
type DividendCorrection struct {
	Company    string        `json:"company"`
	Period     string        `json:"period"`
	OriginalID string        `json:"original_id"`
	DraftID    string        `json:"draft_id,omitempty"`
	State      string        `json:"state"`
	Plan       *DividendPlan `json:"plan"`
}

const declarationRoot = "/tsd2/client/declaration/"

func correctionSource(body []byte, company, id, draft string, period time.Time) error {
	identity, err := readIdentity(string(body))
	if err != nil || identity.checkCompany(company) != nil {
		return errors.New("unverified company on declaration list")
	}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return err
	}
	matches, drafts := 0, 0
	prefix := declarationRoot + id
	for row := range doc.Descendants() {
		if row.Type != html.ElementNode || row.Data != "tr" {
			continue
		}
		cells := declarationCells(row)
		if len(cells) < 7 || cells[1] != "TSD" || cells[3] != period.Format("2006") || strings.TrimLeft(cells[4], "0") != strconv.Itoa(int(period.Month())) {
			continue
		}

		links := map[string]int{}
		for a := range row.Descendants() {
			if a.Type == html.ElementNode && a.Data == "a" {
				links[attribute(a, "href")]++
			}
		}
		if draft != "" && cells[6] == "Pooleli" && links[declarationRoot+draft+"/summary/modify/"] == 1 {
			drafts++
			continue
		}
		matches++
		if cells[6] != "Esitatud" || links[prefix+"/summary/show/"] != 1 || links[prefix+"/repair/"] != 1 {
			return errors.New("expected a single filed original with a repair link and no existing draft")
		}
	}
	if matches != 1 || drafts > 1 || (draft != "" && drafts != 1) {
		return errors.New("missing or ambiguous correction period")
	}
	return nil
}

// Only the observed copy-current-version option and no-payout reason are allowed.
func copyRequest(body []byte, company, id string) (url.Values, error) {
	identity, err := readIdentity(string(body))
	if err != nil || identity.checkCompany(company) != nil {
		return nil, errors.New("unverified company on repair form")
	}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	var token string
	var copyCount, reasonCount, tokenCount, forms int
	for f := range doc.Descendants() {
		if f.Type != html.ElementNode || f.Data != "form" || attribute(f, "action") != declarationRoot+id+"/repair" || !strings.EqualFold(attribute(f, "method"), "post") {
			continue
		}
		forms++
		for n := range f.Descendants() {
			if n.Type != html.ElementNode {
				continue
			}
			switch {
			case n.Data == "input" && attribute(n, "type") == "hidden" && attribute(n, "name") == "_csrf":
				tokenCount++
				token = attribute(n, "value")
			case n.Data == "input" && attribute(n, "type") == "radio" && attribute(n, "name") == "valik" && attribute(n, "value") == "1" && nodeText(n.Parent) == "Soovin parandada kinnitatud deklaratsiooni, moodustan uue versiooni võttes aluseks kinnitatud deklaratsiooni":
				copyCount++
			case n.Data == "option" && attribute(n.Parent, "name") == "reason" && attribute(n, "value") == "VET" && nodeText(n) == "Väljamakset tegelikult ei toimunud":
				reasonCount++
			}
		}
	}
	if forms != 1 || copyCount != 1 || reasonCount != 1 || tokenCount != 1 || token == "" {
		return nil, errors.New("unrecognized e-MTA repair form")
	}
	return url.Values{"_csrf": {token}, "valik": {"1"}, "reason": {"VET"}, "otherReason": {""}}, nil
}

func (c *Client) PrepareDividendCorrection(id, month, amount, draft string, create, apply, check bool) (*DividendCorrection, error) {
	if (draft != "" && (!declarationIDPattern.MatchString(draft) || draft == id || create)) || ((apply || check) && draft == "") || (apply && check) {
		return nil, errors.New("use a distinct draft ID for draft updates and omit --create-draft")
	}
	company := c.session.CompanyCode
	period, err := time.Parse("2006-01", month)
	if err != nil || period.Year() < 2025 || !companyPattern.MatchString(company) || !declarationIDPattern.MatchString(id) {
		return nil, errors.New("require a company, YYYY-MM from 2025 and a numeric declaration ID")
	}
	list, err := c.doGet(baseURL + "/tsd2/client/declarations/" + period.Format("2006"))
	if err != nil {
		return nil, err
	}
	if err = correctionSource(list, company, id, draft, period); err != nil {
		return nil, err
	}
	s, err := c.GetTSDSummary(id)
	if err != nil {
		return nil, err
	}
	if s.Period != fmt.Sprintf("%d/%d", period.Year(), period.Month()) || s.Status != "Esitatud" || s.Currency != "EUR" {
		return nil, errors.New("filed summary period, status or currency mismatch")
	}
	annex, err := c.GetAnnex(id, "annex7")
	if err != nil {
		return nil, err
	}
	filedINF, err := c.annexBody(id, "inf1")
	if err != nil {
		return nil, err
	}
	recipient, err := recipientCode(filedINF)
	if err != nil {
		return nil, err
	}
	inf, err := ParseAnnex(filedINF, "inf1")
	if err != nil {
		return nil, err
	}
	plan, err := PlanDividendRemoval(s, annex, inf, amount)
	if err != nil {
		return nil, err
	}
	result := &DividendCorrection{Company: company, Period: month, OriginalID: id, State: "preview", Plan: plan}
	if draft != "" {
		result.DraftID = draft
		if check {
			return c.finishDraft(result, s, annex, false)
		}
		return c.prepareCopy(result, s, annex, inf, recipient, apply)
	}
	path := declarationRoot + id + "/repair"
	body, err := c.doGet(baseURL + path + "/")
	if err != nil {
		return nil, err
	}
	vals, err := copyRequest(body, company, id)
	if err != nil {
		return nil, err
	}
	if !create {
		return result, nil
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+path, strings.NewReader(vals.Encode()))
	if err != nil {
		return nil, errors.New("creating correction request failed")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", baseURL+path+"/")
	req.Header.Set("Origin", baseURL)
	resp, err := c.doAuthenticated(req)
	if err != nil {
		return nil, errors.New("draft creation uncertain. Check e-MTA before retrying")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusSeeOther {
		return nil, fmt.Errorf("draft creation unverified (HTTP %d). Check e-MTA before retrying", resp.StatusCode)
	}
	loc, err := resp.Location()
	if err != nil || loc.User != nil || loc.RawPath != "" || loc.RawQuery != "" || loc.Fragment != "" || loc.Scheme+"://"+loc.Host != baseURL {
		return nil, errors.New("unknown redirect after draft creation. Inspect e-MTA before retrying")
	}
	match := regexp.MustCompile("^/tsd2/client/declaration/([0-9]+)/summary/modify/$").FindStringSubmatch(loc.Path)
	if len(match) != 2 || match[1] == id {
		return nil, errors.New("draft ID unavailable. Inspect e-MTA before retrying")
	}
	result.DraftID = match[1]
	result.State = "copy_requested_verify_in_portal"
	if _, err = c.draftPage(result, "summary"); err != nil {
		return result, fmt.Errorf("check new draft %s in e-MTA: %w", result.DraftID, err)
	}
	result.State = "draft_copied"
	return result, nil
}
