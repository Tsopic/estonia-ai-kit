package api

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// INF14Status reports a verified portal state. Registration is assigned at
// import and alone does not establish that e-MTA confirmed the declaration.
type INF14Status struct {
	INF14
	Status       string `json:"status"`
	ID           string `json:"id,omitempty"`
	Registration string `json:"registration,omitempty"`
	Registered   string `json:"registered,omitempty"`
}

const (
	infMissing = "No records"
	infDraft   = "In preparation"
	infFiled   = "Confirmed"
)

func (p infPortal) status() (INF14Status, error) {
	_, rows, err := p.list()
	if err != nil {
		return INF14Status{}, err
	}
	if len(rows) == 0 {
		return INF14Status{INF14: p.form, Status: infMissing}, nil
	}
	invalid := errors.New("expected a single unambiguous Q4 INF14 declaration for the year")
	if len(rows) != 1 {
		return INF14Status{}, invalid
	}
	cells := infNodes(rows[0], "td", "", "")
	r := INF14Status{INF14: p.form, Status: nodeText(cells[6]), Registration: nodeText(cells[0]), Registered: nodeText(cells[2])}
	view := infOne(cells[8], "a", "title", "View")
	if _, err = time.Parse("02.01.2006", r.Registered); err != nil || !inf14Digits(r.Registration, 1, 22, true) || nodeText(cells[4]) != "4" || nodeText(cells[5]) != "" || view == nil {
		return INF14Status{}, invalid
	}
	r.ID = strings.TrimSuffix(strings.TrimPrefix(attribute(view, "href"), infList), "/view/")
	if !inf14Digits(r.ID, 1, 22, true) || attribute(view, "href") != infList+r.ID+"/view/" {
		return INF14Status{}, invalid
	}
	edit := infOne(cells[8], "a", "title", "Edit")
	switch r.Status {
	case infDraft:
		if edit == nil || attribute(edit, "href") != infList+r.ID+"/edit/" {
			return INF14Status{}, invalid
		}
	case infFiled:
		if edit != nil {
			return INF14Status{}, invalid
		}
	default:
		return INF14Status{}, invalid
	}
	path := infList + r.ID + "/view/"
	doc, err := p.detail(r, path)
	if err != nil {
		return INF14Status{}, err
	}
	link := infOne(doc, "a", "id", "export")
	if link == nil || attribute(link, "href") != path+"export" {
		return INF14Status{}, errors.New("missing INF14 XML export")
	}
	data, err := p.request(path+"export", nil, "")
	if err != nil {
		return INF14Status{}, err
	}
	remote, err := parseINF14(data, p.form.Company, p.form.Year, true)
	if err != nil || remote != p.form {
		return INF14Status{}, errors.New("e-MTA export differs from the reviewed part III declaration or includes unsupported data")
	}
	return r, nil
}

func (p infPortal) detail(r INF14Status, path string) (*html.Node, error) {
	doc, err := p.page(path)
	if err != nil {
		return nil, err
	}
	invalid := errors.New("cannot verify INF14 declaration identity, period or status")
	form := infOne(doc, "form", "id", "decl-form")
	if form == nil {
		return nil, invalid
	}
	id := infOne(form, "input", "id", "id")
	header := infOne(form, "div", "class", "well well-sm pull-left bold header")
	if id == nil || attribute(id, "value") != r.ID || header == nil {
		return nil, invalid
	}
	var spans []string
	for _, n := range infNodes(header, "span", "", "") {
		spans = append(spans, nodeText(n))
	}
	if len(spans) != 12 || !strings.HasSuffix(spans[3], " "+r.Company) || !slices.Equal(spans, []string{"Form INF14", "|", "Taxpayer:", spans[3], "|", "Year:", r.Year, "Quarter of a year:", "4", "|", "Status:", r.Status}) {
		return nil, invalid
	}
	return doc, nil
}

// CheckINF14 compares the reviewed local XML with the current portal export.
func (c *Client) CheckINF14(xml []byte, company, year string) (INF14Status, error) {
	f, err := ParseINF14(xml, company, year)
	if err != nil {
		return INF14Status{}, err
	}
	return (infPortal{c, f}).status()
}

// Both writes use the same local gate. e-MTA replaces an existing draft on
// import and provides no conditional write. A crashed process leaves a lock
// for the operator to reconcile before allowing another write.
func lockINF14() (func(), error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return nil, errors.New("cannot locate INF14 lock directory")
	}
	dir := filepath.Join(root, "emta-cli")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, errors.New("cannot create INF14 lock directory")
	}
	path := filepath.Join(dir, "inf14.lock")
	if err = os.Mkdir(path, 0700); err != nil {
		return nil, errors.New("cannot acquire INF14 lock. Check other writers and run inf14 status before clearing a stale lock")
	}
	return func() { _ = os.Remove(path) }, nil
}

// ImportINF14 requires an empty year. Verify the resulting draft
// separately because even a successful upload response is not a receipt.
func (c *Client) ImportINF14(xml []byte, company, year string) (INF14Status, error) {
	f, err := ParseINF14(xml, company, year)
	if err != nil {
		return INF14Status{}, err
	}
	unlock, err := lockINF14()
	if err != nil {
		return INF14Status{}, err
	}
	defer unlock()
	p := infPortal{c, f}
	if err = p.upload(xml); err != nil {
		return INF14Status{}, err
	}
	r, err := p.status()
	if err != nil || r.Status != infDraft {
		return INF14Status{}, errors.New("import acknowledged but draft unverified. Run inf14 status before any further action")
	}
	return r, nil
}

// SubmitINF14 confirms exactly one matching draft. The portal's Confirm link
// is a state-changing GET. Never follow it during status checks or on retries.
func (c *Client) SubmitINF14(xml []byte, company, year, id string) (INF14Status, error) {
	if !inf14Digits(id, 1, 22, true) {
		return INF14Status{}, errors.New("a numeric --draft-id is required")
	}
	unlock, err := lockINF14()
	if err != nil {
		return INF14Status{}, err
	}
	defer unlock()
	r, err := c.CheckINF14(xml, company, year)
	if err != nil {
		return INF14Status{}, err
	}
	if r.ID != id {
		return INF14Status{}, errors.New("INF14 draft ID does not match")
	}
	if r.Status == infFiled {
		return r, nil
	}
	if r.Status != infDraft {
		return INF14Status{}, errors.New("no INF14 draft to confirm")
	}
	p := infPortal{c, r.INF14}
	edit := infList + id + "/edit/"
	doc, err := p.detail(r, edit)
	if err != nil {
		return INF14Status{}, err
	}
	a := infOne(doc, "a", "id", "confirmCheck")
	if a == nil || attribute(a, "href") != edit+"confirmCheck" || nodeText(a) != "Confirm" || infAttr(a, "disabled") || slices.Contains(strings.Fields(attribute(a, "class")), "disabled") {
		return INF14Status{}, errors.New("missing or unavailable INF14 confirmation")
	}
	// Re-read the same draft after opening the editor. Reject changes made
	// by another session while the confirmation link was being obtained.
	latest, err := p.status()
	if err != nil || latest != r {
		return INF14Status{}, errors.New("INF14 draft changed or could not be verified immediately before confirmation")
	}
	// Use a fresh connection for this specific GET. A reused connection can
	// cause the HTTP transport to retry a seemingly idempotent request.
	req, err := http.NewRequest(http.MethodGet, baseURL+edit+"confirmCheck", nil)
	if err != nil {
		return INF14Status{}, errors.New("cannot build INF14 confirmation")
	}
	req.Header.Set("Accept-Language", "en")
	req.Header.Set("Referer", baseURL+edit)
	client := *c.session.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if t, ok := client.Transport.(*http.Transport); ok {
		fresh := t.Clone()
		fresh.DisableKeepAlives = true
		client.Transport = fresh
	} else if fresh, ok := client.Transport.(interface{ FreshTransport() http.RoundTripper }); ok {
		client.Transport = fresh.FreshTransport()
	} else {
		return INF14Status{}, errors.New("cannot isolate INF14 confirmation transport")
	}
	resp, err := client.Do(req)
	if err == nil {
		resp.Body.Close()
	}
	// A timeout or redirect can both follow a successful filing. Reconcile
	// from a fresh list and XML export without sending a second confirmation.
	result, checkErr := p.status()
	if checkErr != nil || result.ID != id || result.Registration != r.Registration || result.Status != infFiled {
		return INF14Status{}, errors.New("INF14 confirmation unverified. Run inf14 status and reconcile before retrying")
	}
	return result, nil
}
