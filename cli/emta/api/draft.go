package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

func (r *DividendCorrection) path(section string) string {
	return declarationRoot + r.DraftID + "/" + section + "/modify/"
}

func (c *Client) draftPage(r *DividendCorrection, section string) ([]byte, error) {
	b, err := c.doGet(baseURL + r.path(section))
	if err != nil {
		return nil, err
	}
	who, err := readIdentity(string(b))
	if err != nil || who.checkCompany(r.Company) != nil || who.status != "Pooleli" || who.currency != "EUR" || who.year+"-"+fmt.Sprintf("%02s", who.month) != r.Period {
		return nil, errors.New("draft does not match company, month, currency or draft status")
	}
	if section == "summary" {
		doc, err := html.Parse(bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		vet, form := false, false
		for n := range doc.Descendants() {
			if n.Data == "option" && n.Parent != nil && attribute(n.Parent, "name") == "reasonCode" && attribute(n, "value") == "VET" && hasAttr(n, "selected") {
				vet = true
			}
			if n.Data == "form" && attribute(n, "id") == "SummaryForm" && attribute(n, "action") == strings.TrimSuffix(r.path("summary"), "/") {
				form = true
			}
		}
		if !vet || !form {
			return nil, errors.New("expected a correction for a payout that did not take place")
		}
	}
	return b, nil
}

func hasAttr(n *html.Node, k string) bool {
	for _, a := range n.Attr {
		if a.Key == k {
			return true
		}
	}
	return false
}
func class(n *html.Node, k string) bool {
	for _, s := range strings.Fields(attribute(n, "class")) {
		if s == k {
			return true
		}
	}
	return false
}

func oneNode(doc *html.Node, match func(*html.Node) bool) *html.Node {
	var result *html.Node
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && match(n) {
			if result != nil {
				return nil
			}
			result = n
		}
	}
	return result
}
func nodeWithID(doc *html.Node, id string) *html.Node {
	return oneNode(doc, func(n *html.Node) bool { return attribute(n, "id") == id })
}

func draftForm(body []byte, id string) (*html.Node, string, error) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	f := nodeWithID(doc, id)
	if f == nil || f.Data != "form" || nodeWithID(f, "saveAppendix") == nil {
		return nil, "", errors.New("unsupported draft form")
	}
	key := oneNode(f, func(n *html.Node) bool {
		return n.Parent == f && n.Data == "input" && attribute(n, "type") == "hidden" && attribute(n, "name") == "id"
	})
	if key == nil || !declarationIDPattern.MatchString(attribute(key, "value")) {
		return nil, "", errors.New("missing draft component ID")
	}
	return f, attribute(key, "value"), nil
}

// Refuse populated detail grids. Only the scalar 7008 input is cleared.
// Preserve the other form values, including the carried equity totals.
func draftSeven(body []byte, plan *DividendPlan) (string, []byte, error) {
	f, id, err := draftForm(body, "l7-form")
	if err != nil {
		return "", nil, err
	}
	for n := range f.Descendants() {
		if n.Data == "tbody" && class(n, "group") && !class(n, "template") {
			return "", nil, errors.New("annex 7 contains detail rows")
		}
	}
	data := map[string]any{"id": id, "tsd_L7_5": map[string]any{}}
	names := regexp.MustCompile("^[cx][0-9]{4}[a-zA-Z0-9_]+$")
	if nodeWithID(f, "Appendix7Form5") != nil {
		return "", nil, errors.New("unsupported annex 7 part 5")
	}
	for _, block := range []string{"Appendix7Form1", "Appendix7Form1a", "Appendix7Form1b", "Appendix7Form2", "Appendix7Table1c"} {
		section := nodeWithID(f, block)
		if section != nil && block == "Appendix7Table1c" {
			section = oneNode(section, func(n *html.Node) bool { return n.Data == "tbody" && class(n, "total-line-group") })
		}
		if section == nil {
			return "", nil, errors.New("missing annex 7 section")
		}
		for n := range section.Descendants() {
			if n.Type != html.ElementNode || (n.Data != "input" && n.Data != "select" && n.Data != "textarea") {
				continue
			}
			name, v := attribute(n, "name"), attribute(n, "value")
			if _, ok := data[name]; ok || n.Data != "input" || !names.MatchString(name) || attribute(n, "data-type") != "number" || !hasAttr(n, "value") {
				return "", nil, errors.New("unsupported annex 7 field")
			}
			value, e := dividendCents(v)
			if e != nil {
				return "", nil, e
			}
			if name == "c7008_DivKokku" {
				if dividendEUR(value) != plan.Amount || hasAttr(n, "disabled") {
					return "", nil, errors.New("draft dividend changed")
				}
				data[name] = nil
			} else if v == "" {
				data[name] = nil
			} else {
				if !hasAttr(n, "disabled") && value != 0 {
					return "", nil, errors.New("additional editable amount present")
				}
				data[name] = json.Number(dividendEUR(value))
			}
		}
	}
	if _, ok := data["c7008_DivKokku"]; !ok {
		return "", nil, errors.New("missing dividend input")
	}
	payload, err := json.Marshal(data)
	return id, payload, err
}

// Compare the actual identifier locally, before the display parser masks it.
// Never put recipient data in the returned plan, error messages or logs.
func recipientCode(body []byte) (string, error) {
	doc, e := html.Parse(bytes.NewReader(body))
	if e != nil {
		return "", e
	}
	table := nodeWithID(doc, "Inf1Table1")
	if table == nil {
		return "", errors.New("missing INF 1 table")
	}
	row := oneNode(table, func(n *html.Node) bool { return n.Data == "tbody" && class(n, "group") && !class(n, "template") })
	if row == nil {
		return "", errors.New("expected exactly one stored recipient")
	}
	input := oneNode(row, func(n *html.Node) bool { return n.Data == "input" && attribute(n, "name") == "c13000_EstRegkood" })
	if input == nil || !regexp.MustCompile("^[0-9]{11}$").MatchString(attribute(input, "value")) {
		return "", errors.New("expected domestic individual recipient")
	}
	return attribute(input, "value"), nil
}

func draftRecipient(body []byte, plan *DividendPlan, recipient string) (string, error) {
	current, e := recipientCode(body)
	if e != nil || current != recipient {
		return "", errors.New("INF 1 draft recipient differs from filed return")
	}
	f, _, err := draftForm(body, "inf1-form")
	if err != nil {
		return "", err
	}
	table := nodeWithID(f, "Inf1Table1")
	if table == nil {
		return "", errors.New("missing INF 1 table")
	}
	row := oneNode(table, func(n *html.Node) bool { return n.Data == "tbody" && class(n, "group") && !class(n, "template") })
	if row == nil || !class(row, "viewing") {
		return "", errors.New("expected one stored INF 1 recipient")
	}
	for n := range f.Descendants() {
		if n.Data == "li" && class(n.Parent, "pagination") && !class(n, "disabled") && !(class(n, "active") && nodeText(n) == "1") {
			return "", errors.New("multiple INF 1 pages")
		}
	}
	var id, amount, code string
	for n := range row.Descendants() {
		if n.Data == "input" {
			switch attribute(n, "name") {
			case "id":
				id = attribute(n, "value")
			case "c13060_VmSumma":
				amount = attribute(n, "value")
			}
		}
		if n.Data == "option" && hasAttr(n, "selected") && attribute(n.Parent, "name") == "c13050_VmValiKood" {
			code = attribute(n, "value")
		}
	}
	value, e := dividendCents(amount)
	if !declarationIDPattern.MatchString(id) || code != "DK" || e != nil || dividendEUR(value) != plan.Amount {
		return "", errors.New("unexpected INF 1 recipient row")
	}
	return id, nil
}

func (c *Client) prepareCopy(r *DividendCorrection, s *TSDSummary, annex, inf [][]string, recipient string, apply bool) (*DividendCorrection, error) {
	summary, err := c.draftPage(r, "summary")
	if err != nil {
		return nil, err
	}
	ds, err := parseTSDSummary(string(summary), r.Company)
	if err == nil && apply {
		for _, line := range ds.Lines {
			if line.Code == "114" && line.Amount == "0,00" {
				return c.finishDraft(r, s, annex, true)
			}
		}
	}
	if err != nil || !reflect.DeepEqual(ds.Lines, s.Lines) {
		return nil, errors.New("copied summary differs from original")
	}
	var key, row string
	var payload []byte
	for _, section := range []string{"appendix7", "inf1"} {
		if !bytes.Contains(summary, []byte("href="+fmt.Sprintf("%q", r.path(section)))) {
			return nil, errors.New("missing draft link")
		}
		b, e := c.draftPage(r, section)
		if e != nil {
			return nil, e
		}
		if section == "appendix7" {
			key, payload, err = draftSeven(b, r.Plan)
		} else {
			row, err = draftRecipient(b, r.Plan, recipient)
		}
		if err != nil {
			return nil, err
		}
	}
	da, err := c.GetAnnex(r.DraftID, "annex7")
	if err != nil {
		return nil, err
	}
	di, err := c.GetAnnex(r.DraftID, "inf1")
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(annex, da) || !reflect.DeepEqual(inf, di) {
		return nil, errors.New("draft annexes differ from filed return")
	}
	r.State = "draft_ready_to_update"
	if !apply {
		return r, nil
	}
	if err = c.draftChange(r, "appendix7", key, payload); err != nil {
		return nil, fmt.Errorf("check annex 7 before retrying: %w", err)
	}
	after, err := c.GetAnnex(r.DraftID, "annex7")
	if err != nil {
		return nil, fmt.Errorf("read back saved annex 7 before continuing: %w", err)
	}
	if err = removedFromSeven(annex, after); err != nil {
		return nil, fmt.Errorf("annex 7 save needs review, INF 1 untouched: %w", err)
	}
	fresh, err := c.draftPage(r, "inf1")
	if err != nil {
		return nil, fmt.Errorf("annex 7 saved, check INF 1: %w", err)
	}
	actual, err := draftRecipient(fresh, r.Plan, recipient)
	if err != nil || actual != row {
		return nil, errors.New("annex 7 saved, INF 1 changed. Check the draft manually")
	}
	if err = c.draftChange(r, "inf1", row, nil); err != nil {
		return nil, fmt.Errorf("annex 7 saved, check INF 1 manually: %w", err)
	}
	return c.finishDraft(r, s, annex, true)
}

// Keep writes restricted to draft forms. Do not retry if the outcome is uncertain.
func (c *Client) draftChange(r *DividendCorrection, section, id string, payload []byte) error {
	action := map[string]string{"appendix7": "save", "inf1": "delete-row"}[section]
	if section == "empty-inf1" {
		action = "delete"
		section = "inf1"
	}
	if action == "" || !declarationIDPattern.MatchString(id) || !declarationIDPattern.MatchString(r.DraftID) || r.DraftID == r.OriginalID {
		return errors.New("invalid draft action")
	}
	target := baseURL + declarationRoot + r.DraftID + "/" + section + "/" + action + "?id=" + id
	req, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return errors.New("invalid draft request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Referer", baseURL+r.path(section))
	req.Header.Set("Origin", baseURL)
	for _, cookie := range c.session.Client.Jar.Cookies(req.URL) {
		if cookie.Name == "XSRF-TOKEN" {
			token, _ := url.PathUnescape(cookie.Value)
			req.Header.Set("X-XSRF-TOKEN", token)
			break
		}
	}
	if req.Header.Get("X-XSRF-TOKEN") == "" {
		return errors.New("no draft form token")
	}
	resp, err := c.doAuthenticated(req)
	if err != nil {
		return errors.New("uncertain draft save")
	}
	defer resp.Body.Close()
	var reply struct {
		OK bool `json:"ok"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&reply) != nil || !reply.OK {
		return fmt.Errorf("unconfirmed draft save (HTTP %d)", resp.StatusCode)
	}
	return nil
}

// Compare the reloaded annex with the filed scalar rows. Calculated tax
// cells are controlled by e-MTA. No unrelated balance may change.
func removedFromSeven(before, after [][]string) error {
	if len(before) < 2 || len(before) != len(after) {
		return errors.New("unexpected saved annex layout")
	}
	for i, row := range before[1:] {
		saved := after[i+1]
		if len(row) != 3 || len(saved) != 3 || row[0] != saved[0] {
			return errors.New("saved annex codes changed")
		}
		switch row[0] {
		case "7008", "7217", "7218", "7200":
			value, err := dividendCents(saved[2])
			if err != nil || value != 0 {
				return errors.New("dividend or tax still present on annex 7")
			}
		default:
			if row[2] != saved[2] {
				return errors.New("unrelated amount changed on annex 7")
			}
		}
	}
	return nil
}

func (c *Client) verifyDraft(r *DividendCorrection, s *TSDSummary) error {
	body, err := c.draftPage(r, "inf1")
	if err != nil {
		return err
	}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return err
	}
	table := nodeWithID(doc, "Inf1Table1")
	if table == nil {
		return errors.New("missing INF 1 table")
	}
	for n := range table.Descendants() {
		if n.Data == "tbody" && class(n, "group") && !class(n, "template") {
			return errors.New("stored INF 1 row remains")
		}
	}
	b, err := c.draftPage(r, "summary")
	if err != nil {
		return err
	}
	ds, err := parseTSDSummary(string(b), r.Company)
	if err != nil || len(ds.Lines) != len(s.Lines) {
		return errors.New("unexpected summary after saving draft")
	}
	for i, l := range s.Lines {
		current := ds.Lines[i]
		if l.Code != current.Code {
			return errors.New("summary codes changed")
		}
		want, e := dividendCents(l.Amount)
		if e != nil {
			return e
		}
		if l.Code == "114" {
			want = 0
		}
		if l.Code == "118" {
			want, e = dividendCents(r.Plan.After)
			if e != nil {
				return e
			}
		}
		value, e := dividendCents(current.Amount)
		if e != nil || value != want {
			return fmt.Errorf("check recalculated draft summary code %s in e-MTA", l.Code)
		}
	}
	return nil
}
