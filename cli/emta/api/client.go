package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/auth"
)

var baseURL = "https://maasikas.emta.ee"

type Client struct {
	session     *auth.Session
	initialized bool
}

func NewClient(session *auth.Session) *Client {
	return &Client{session: session}
}

type Principal struct {
	ID      int    `json:"principalPersonId"`
	Code    string `json:"principalPersonCode"`
	Name    string `json:"principalPersonName"`
	Type    string `json:"principalPersonType"`
	Country string `json:"principalPersonCountry"`
}

// ensureSession establishes a TSD session using saved cookies.
// It selects the configured principal in WFM before opening TSD. If TSD still
// redirects to WFM for principal selection, it follows the validate redirect.
func (c *Client) ensureSession() error {
	if c.initialized {
		return nil
	}

	// TSD answers 500 until the principal is selected in WFM, and no longer
	// redirects there to ask for it.
	if c.session.PrincipalID <= 0 {
		return fmt.Errorf("no selected principal. Run 'emta login' again")
	}
	if err := c.setPrincipalWithToken(c.session.PrincipalID); err != nil {
		return err
	}

	year := strconv.Itoa(time.Now().Year())
	tsdURL := baseURL + "/tsd2/client/declarations/" + year

	// Try going directly to TSD. If we have valid cookies from a recent
	// login, this will either succeed or redirect to WFM for principal selection.
	var wfmRedirect bool
	var redirectURI string
	origRedirect := c.session.Client.CheckRedirect
	c.session.Client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		reqURL := req.URL.String()
		if strings.Contains(reqURL, "/wfm/client/principal") {
			wfmRedirect = true
			if ru := req.URL.Query().Get("redirect_uri"); ru != "" {
				redirectURI = ru
			}
			return http.ErrUseLastResponse
		}
		if strings.Contains(reqURL, "/v1/login") {
			return http.ErrUseLastResponse
		}
		if len(via) >= 20 {
			return fmt.Errorf("stopped after %d redirects", len(via))
		}
		return nil
	}

	resp, err := c.session.Client.Get(tsdURL)
	c.session.Client.CheckRedirect = origRedirect

	if err != nil {
		return fmt.Errorf("accessing TSD: %w", err)
	}
	io.ReadAll(resp.Body)
	resp.Body.Close()

	finalURL := resp.Request.URL.String()

	if strings.Contains(finalURL, "/v1/login") {
		return fmt.Errorf("session expired. Please run 'emta login' again")
	}

	// Direct access worked
	if !wfmRedirect && strings.Contains(finalURL, "/tsd2/") {
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return fmt.Errorf("TSD returned status %d at %s", resp.StatusCode, resp.Request.URL.Host+resp.Request.URL.Path)
		}
		c.initialized = true
		return nil
	}

	// Need to go through WFM principal selection
	if !wfmRedirect {
		return fmt.Errorf("unexpected TSD redirect. Run emta login again")
	}

	if redirectURI == "" {
		return fmt.Errorf("missing TSD redirect")
	}
	validateURL := baseURL + "/wfm-api/redirect/client/v2/validate?redirect_uri=" + url.QueryEscape(redirectURI)
	resp, err = c.session.Client.Get(validateURL)
	if err != nil {
		return fmt.Errorf("validating TSD redirect failed")
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Request.URL.String(), baseURL+"/tsd2/") {
		return fmt.Errorf("TSD session validation failed")
	}

	c.initialized = true
	return nil
}

func (c *Client) setPrincipalWithToken(principalID int) error {
	return c.setPrincipalFrom(0, principalID)
}

func (c *Client) setPrincipalFrom(currentID, principalID int) error {
	body, _ := json.Marshal(map[string]int{"principalPersonId": principalID})
	req, err := http.NewRequest("PUT", baseURL+"/wfm-api/client/v1/principal", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating set-principal request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/plain, */*")

	if currentID > 0 {
		req.Header.Set("X-Principal-Person-Id", strconv.Itoa(currentID))
	}
	resp, err := c.doAuthenticated(req)
	if err != nil {
		return fmt.Errorf("setting principal: %w", err)
	}
	defer resp.Body.Close()
	// A repeated selection may return 409. The company switch also checks
	// the portal identity before it updates the local session.
	if resp.StatusCode == http.StatusConflict {
		return nil
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("setting principal failed: status %d", resp.StatusCode)
	}
	if currentID != 0 {
		return c.finishCompanySwitch(resp.Body)
	}
	return nil
}

// SetupTSDSession navigates the full WFM → TSD flow during login,
// establishing all necessary session cookies. Should be called after
// principal selection, while we still have a live auth session.
func (c *Client) SetupTSDSession() error {
	return c.ensureSession()
}

// FetchPrincipals lists available principals using the customer portal's
// access token. This can be called right after login, before TSD session setup.
func (c *Client) FetchPrincipals() ([]Principal, error) {
	return c.fetchPrincipalsFor(0)
}

func (c *Client) fetchPrincipalsFor(currentID int) ([]Principal, error) {
	req, err := http.NewRequest("GET", baseURL+"/wfm-api/client/v1/principals", nil)
	if err != nil {
		return nil, fmt.Errorf("creating principals request: %w", err)
	}
	req.Header.Set("Accept", "application/json, text/plain, */*")

	if currentID > 0 {
		req.Header.Set("X-Principal-Person-Id", strconv.Itoa(currentID))
	}
	resp, err := c.doAuthenticated(req)
	if err != nil {
		return nil, fmt.Errorf("listing principals: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("listing principals failed: status %d", resp.StatusCode)
	}
	var principals []Principal
	if err := json.NewDecoder(resp.Body).Decode(&principals); err != nil {
		return nil, fmt.Errorf("invalid principals response")
	}
	return principals, nil
}

// Do not forward the session ID or bearer token on redirects.
func (c *Client) doAuthenticated(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+c.session.AccessToken)
	req.Header.Set("X-Application-Id", c.session.ApplicationID)
	req.Header.Set("X-Session-Id", c.session.SessionID)
	req.Header.Set("X-Role", c.session.Role)
	client := *c.session.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client.Do(req)
}

func (c *Client) doGet(rawURL string) ([]byte, error) {
	if err := c.ensureSession(); err != nil {
		return nil, err
	}
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	client := *c.session.Client
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("stopped after %d redirects", len(via))
		}
		if next.URL.Scheme != req.URL.Scheme || next.URL.Host != req.URL.Host {
			return http.ErrUseLastResponse
		}
		if next.URL.Path == "/v1/authorize" || strings.HasPrefix(next.URL.Path, "/tsd2/") {
			return nil
		}
		return http.ErrUseLastResponse
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("TSD read failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected TSD status %d. Check your login", resp.StatusCode)
	}
	const limit = 32 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return nil, fmt.Errorf("invalid or oversized TSD response")
	}
	return body, nil
}

// TSD types

type TSDDeclaration struct {
	RegNo          string
	Form           string
	SubmissionDate string
	Year           string
	Month          string
	Status         string
	Method         string
	ModifiedBy     string
	DeclarationID  string // extracted from the show link
	ShowURL        string
}

type TSDSummaryLine struct {
	Label  string
	Code   string
	Amount string
}

type TSDSummary struct {
	Form     string // "FORM TSD"
	Period   string // "2026/1"
	Status   string // "Submitted"
	Currency string // "EUR"
	Person   string // company/person name
	Lines    []TSDSummaryLine
}

type TSDListResult struct {
	Person       string // company/person name from the page header
	Declarations []TSDDeclaration
}

// GetTSDList fetches the list of TSD declarations for a given year.
// It scrapes the HTML page at /tsd2/client/declarations/{year}
func (c *Client) GetTSDList(year string) (*TSDListResult, error) {
	if len(year) != 4 || !declarationIDPattern.MatchString(year) {
		return nil, fmt.Errorf("expected a four-digit year")
	}
	body, err := c.doGet(baseURL + "/tsd2/client/declarations/" + year)
	if err != nil {
		return nil, fmt.Errorf("fetching TSD list: %w", err)
	}
	return parseTSDList(string(body), c.session.CompanyCode)
}

func declarationCells(row *html.Node) []string {
	var cells []string
	for child := row.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && child.Data == "td" {
			cells = append(cells, nodeText(child))
		}
	}
	return cells
}

func parseTSDList(page string, company string) (*TSDListResult, error) {
	id, err := readIdentity(page)
	if err != nil {
		return nil, err
	}
	if err := id.checkCompany(company); err != nil {
		return nil, err
	}
	result := &TSDListResult{Person: id.displayName()}
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil || !strings.Contains(page, "<tbody") {
		return nil, fmt.Errorf("unrecognized TSD list. Check the portal")
	}
	showRe := regexp.MustCompile(`^/tsd2/client/declaration/([0-9]+)/summary/show/$`)
	for row := range doc.Descendants() {
		if row.Type != html.ElementNode || row.Data != "tr" {
			continue
		}
		// Drafts omit the date wrapper and have no registration number.
		// Use cell positions so the month and status cannot shift.
		cells := declarationCells(row)
		if len(cells) < 8 || cells[1] != "TSD" {
			continue
		}
		decl := TSDDeclaration{RegNo: cells[0], Form: cells[1], SubmissionDate: cells[2],
			Year: cells[3], Month: cells[4], Status: cells[6], Method: cells[7]}
		if len(cells) > 8 {
			decl.ModifiedBy = cells[8]
		}
		for link := range row.Descendants() {
			if link.Data != "a" {
				continue
			}
			if m := showRe.FindStringSubmatch(attribute(link, "href")); m != nil {
				if decl.DeclarationID != "" && decl.DeclarationID != m[1] {
					return nil, fmt.Errorf("ambiguous TSD list row")
				}
				decl.DeclarationID, decl.ShowURL = m[1], m[0]
			}
		}
		if decl.RegNo != "" || decl.DeclarationID != "" {
			result.Declarations = append(result.Declarations, decl)
		}
	}

	return result, nil
}

// GetTSDSummary fetches the TSD summary form (codes 110-119) for a given declaration.
func (c *Client) GetTSDSummary(declarationID string) (*TSDSummary, error) {
	if !declarationIDPattern.MatchString(declarationID) {
		return nil, fmt.Errorf("expected a numeric declaration ID")
	}
	body, err := c.doGet(baseURL + "/tsd2/client/declaration/" + declarationID + "/summary/show/")
	if err != nil {
		return nil, fmt.Errorf("fetching TSD summary: %w", err)
	}
	return parseTSDSummary(string(body), c.session.CompanyCode)
}

func parseTSDSummary(html string, company string) (*TSDSummary, error) {
	html = strings.NewReplacer("&nbsp;", " ", "&#160;", " ", "&#8239;", " ").Replace(html)
	id, err := readIdentity(html)
	if err != nil {
		return nil, err
	}
	if err := id.checkCompany(company); err != nil {
		return nil, err
	}
	if company != "" {
		if err := id.checkForm(); err != nil {
			return nil, err
		}
	}
	summary := &TSDSummary{Form: "FORM TSD", Period: id.year + "/" + id.month, Person: id.displayName(), Status: id.status, Currency: id.currency}

	// Extract summary lines
	codeRe := regexp.MustCompile(`<td class="type"><b>(\d+)</b></td>\s*<td class="right">\s*([-+0-9][0-9.,\s\x{a0}\x{202f}]*)\s*</td>`)
	codeMatches := codeRe.FindAllStringSubmatchIndex(html, -1)

	for _, idx := range codeMatches {
		code := html[idx[2]:idx[3]]
		amount := strings.TrimSpace(html[idx[4]:idx[5]])

		// Look backwards from this match to find the label
		start := idx[0] - 500
		if start < 0 {
			start = 0
		}
		preceding := html[start:idx[0]]
		label := ""

		strongRe := regexp.MustCompile(`<strong>([^<]+)</strong>`)
		if m := strongRe.FindAllStringSubmatch(preceding, -1); len(m) > 0 {
			label = strings.TrimSpace(m[len(m)-1][1])
		}

		if label == "" {
			spanRe := regexp.MustCompile(`<span>([^<]+)</span>`)
			if m := spanRe.FindAllStringSubmatch(preceding, -1); len(m) > 0 {
				label = strings.TrimSpace(m[len(m)-1][1])
			}
		}

		summary.Lines = append(summary.Lines, TSDSummaryLine{
			Label:  label,
			Code:   code,
			Amount: amount,
		})
	}

	if id.year == "" || id.month == "" || len(summary.Lines) == 0 {
		return nil, fmt.Errorf("unrecognized TSD summary. Check the portal")
	}
	return summary, nil
}
