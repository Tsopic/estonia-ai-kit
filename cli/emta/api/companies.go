package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// Company is a legal entity available to the current Smart-ID user. The
// portal's internal principal ID stays inside the client.
type Company struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func estonianCompany(p Principal) bool {
	return p.Type == "LEGAL" && p.Country == "EE" && p.ID > 0 && companyPattern.MatchString(p.Code)
}

// After login WFM requires the active principal in the request header.
// Another tab may have changed it since the last keychain update.
func (c *Client) representedPeople() (int, []Principal, error) {
	who, err := (&settlements{client: c}).portalCompany()
	if err != nil {
		return 0, nil, err
	}
	currentID, err := strconv.Atoi(who.ID.String())
	if err != nil || currentID <= 0 {
		return 0, nil, errors.New("no active e-MTA principal. Run emta login again")
	}
	people, err := c.fetchPrincipalsFor(currentID)
	return currentID, people, err
}

func (c *Client) Companies() ([]Company, error) {
	_, people, err := c.representedPeople()
	if err != nil {
		return nil, err
	}
	result := make([]Company, 0)
	for _, p := range people {
		if estonianCompany(p) {
			result = append(result, Company{Code: p.Code, Name: CleanCell(p.Name)})
		}
	}
	return result, nil
}

// SelectCompany resolves the current mandates on every switch. A successful
// PUT (or a 409) alone does not establish which company is active.
func (c *Client) SelectCompany(code string) (Company, error) {
	if !companyPattern.MatchString(code) {
		return Company{}, errors.New("expected an eight-digit Estonian registry code")
	}
	current, people, err := c.representedPeople()
	if err != nil {
		return Company{}, err
	}
	var selected Principal
	for _, p := range people {
		if p.Code != code || !estonianCompany(p) {
			continue
		}
		if selected.ID != 0 {
			return Company{}, errors.New("ambiguous company in e-MTA representation list")
		}
		selected = p
	}
	if selected.ID == 0 {
		return Company{}, errors.New("no matching Estonian company in e-MTA representation list")
	}
	c.initialized = false
	if current != selected.ID {
		if err := c.setPrincipalFrom(current, selected.ID); err != nil {
			return Company{}, err
		}
	}
	if err := (&settlements{client: c}).verifyPortalCompany(code, selected.ID); err != nil {
		return Company{}, err
	}
	c.session.PrincipalID = selected.ID
	c.session.CompanyCode = code
	return Company{Code: code, Name: CleanCell(selected.Name)}, nil
}

// e-MTA sometimes returns a WFM validation step. Only navigate to the
// known endpoint, with a fixed return address and no API authorization headers.
func (c *Client) finishCompanySwitch(body io.Reader) error {
	const validate = "/wfm-api/redirect/client/v2/validate"
	const landing = "/customer-portal/client/taxes"
	const limit = 64 << 10
	invalid := errors.New("unable to validate e-MTA company switch. Check the active company before continuing")
	b, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil || len(b) > limit {
		return invalid
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return nil
	}
	var result struct{ RedirectURL string }
	if json.Unmarshal(b, &result) != nil {
		return invalid
	}
	if result.RedirectURL == "" {
		return nil
	}
	if result.RedirectURL != baseURL+validate {
		return invalid
	}
	client := *c.session.Client
	client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		u := r.URL
		if len(via) >= 10 || u.User != nil || u.Scheme != via[0].URL.Scheme || u.Host != via[0].URL.Host || u.RawPath != "" || u.Fragment != "" {
			return http.ErrUseLastResponse
		}
		switch u.Path {
		case "/v1/authorize", validate, landing:
			return nil
		}
		return http.ErrUseLastResponse
	}
	resp, err := client.Get(baseURL + validate + "?redirect_uri=" + url.QueryEscape(baseURL+landing))
	if err != nil {
		return invalid
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Request.URL.Path != landing {
		return invalid
	}
	return nil
}
