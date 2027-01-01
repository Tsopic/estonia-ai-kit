package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"mime"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// The settlements application has its own token. Use the existing login's
// cookie jar for the initial page, never the TSD or dashboard bearer token.
const (
	settlementsPage = "/payments-and-settlements-client/balance-query"
	settlementsAPI  = "/payments-and-settlements-api/client"
)

type settlements struct {
	client *Client
	token  string
}

func (c *Client) openSettlements(company string) (*settlements, error) {
	if !companyPattern.MatchString(company) || c.session.CompanyCode != company || c.session.PrincipalID <= 0 {
		return nil, errors.New("use emta login --company with the requested eight-digit registry code")
	}
	p := &settlements{client: c}
	if _, err := p.read(settlementsPage, "text/html"); err != nil {
		return nil, err
	}
	var auth struct{ AccessToken string }
	if err := p.decode("/session-user-token", &auth); err != nil {
		return nil, err
	}
	if auth.AccessToken == "" {
		return nil, errors.New("missing settlements token. Run emta login again")
	}
	p.token = auth.AccessToken
	var user struct {
		Principal struct {
			PrincipalID         int
			PrincipalCode       string
			PrincipalPersonType string
		}
	}
	if err := p.data("/session-user", &user); err != nil {
		return nil, err
	}
	who := user.Principal
	if who.PrincipalPersonType != "LEGAL" || who.PrincipalCode != company || who.PrincipalID != c.session.PrincipalID {
		return nil, errors.New("e-MTA represented company does not match the saved session and requested registry code")
	}
	return p, nil
}

func (p *settlements) read(path, kind string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, baseURL+path, nil)
	if err != nil {
		return nil, errors.New("cannot build e-MTA request")
	}
	req.Header.Set("Accept", kind)
	s := p.client.session
	client := *s.Client
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		// Only the cookie-based bootstrap may need an authorization round trip.
		if path == settlementsPage && len(via) < 10 && next.URL.Scheme == req.URL.Scheme && next.URL.Host == req.URL.Host &&
			(next.URL.Path == "/v1/authorize" || strings.HasPrefix(next.URL.Path, "/payments-and-settlements-client/")) {
			return nil
		}
		return http.ErrUseLastResponse
	}
	if p.token != "" {
		req.Header.Set("X-Principal-Person-Id", strconv.Itoa(s.PrincipalID))
		req.Header.Set("Authorization", "Bearer "+p.token)
	}
	var resp *http.Response
	if path == "/customer-portal/client/user" || strings.HasPrefix(path, "/dashboard-api/") {
		resp, err = p.client.doAuthenticated(req)
	} else {
		resp, err = client.Do(req)
	}
	if err != nil {
		return nil, errors.New("e-MTA request failed")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return nil, errors.New("e-MTA authentication required. Run emta login again")
	case http.StatusForbidden:
		return nil, errors.New("e-MTA denied access to accounting data")
	case http.StatusConflict:
		return nil, errors.New("e-MTA session conflict. Check the represented company and sign in again")
	default:
		return nil, fmt.Errorf("unexpected e-MTA response (HTTP %d). Check login and permissions", resp.StatusCode)
	}
	media, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if media != kind {
		return nil, errors.New("unexpected e-MTA content type. Check login and export format")
	}
	const limit = 32 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return nil, errors.New("cannot read e-MTA response or it exceeds 32 MiB")
	}
	return body, nil
}

func (p *settlements) decode(path string, out any) error {
	b, err := p.read(settlementsAPI+path, "application/json")
	if err != nil {
		return err
	}
	if json.Unmarshal(b, out) != nil {
		return errors.New("invalid e-MTA settlements response")
	}
	return nil
}

// total counts the complete list. Never interpret a rejected filter, a
// missing data field or a partial response as an empty statement.
func (p *settlements) data(path string, out any) error {
	var envelope struct {
		OK       bool
		Data     json.RawMessage
		Total    *int
		Messages []struct{ Level string }
	}
	if err := p.decode(path, &envelope); err != nil {
		return err
	}
	for _, message := range envelope.Messages {
		if message.Level == "ERROR" || message.Level == "FATAL" {
			envelope.OK = false
		}
	}
	if !envelope.OK || len(envelope.Data) == 0 {
		return errors.New("e-MTA rejected the query. Check the dates, company and permissions")
	}
	if out == nil {
		// The balance-query preflight returns an explicit null on success.
		if !bytes.Equal(envelope.Data, []byte("null")) {
			return errors.New("unexpected e-MTA balance query check")
		}
		return nil
	}
	if bytes.Equal(envelope.Data, []byte("null")) || json.Unmarshal(envelope.Data, out) != nil {
		return errors.New("missing or invalid e-MTA data")
	}
	if envelope.Data[0] == '[' {
		rows := reflect.ValueOf(out).Elem()
		if rows.Kind() != reflect.Slice || envelope.Total == nil || *envelope.Total != rows.Len() {
			return errors.New("incomplete e-MTA list. Try a shorter period")
		}
	}
	return nil
}

func validDay(date string) bool {
	d, err := time.Parse(time.DateOnly, date)
	return err == nil && d.Year() > 0
}

// Amounts are exact EUR decimal strings. A JSON null or missing field must
// never silently acquire the monetary value zero.
type EUR string

func (e *EUR) UnmarshalJSON(b []byte) error {
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	m, err := prepaymentMoney(n.String())
	if err != nil {
		return err
	}
	*e = EUR(m)
	return nil
}

type PrepayBalance struct {
	Type    string `json:"prepayAccountTypeCode"`
	Balance EUR    `json:"balance"`
}
type ClaimBalance struct {
	ClaimTypeCode    string `json:"claimTypeCode"`
	TaxPeriodCode    string `json:"taxPeriodCode"`
	DocumentTypeCode string `json:"documentTypeCode"`
	DocumentNr       string `json:"documentNr"`
	Balance          EUR    `json:"balance"`
}
type BalanceReport struct {
	Company     string          `json:"company"`
	AsOf        string          `json:"asOf"`
	Basis       string          `json:"basis"`
	Currency    string          `json:"currency"`
	Accounts    []PrepayBalance `json:"accounts"`
	Claims      []ClaimBalance  `json:"claims"`
	ClaimsTotal string          `json:"claimsTotal"`
	Interest    EUR             `json:"interest,omitempty"`
}

func (c *Client) Balance(company, date, basis string) (*BalanceReport, error) {
	if !validDay(date) {
		return nil, errors.New("--as-of requires YYYY-MM-DD")
	}
	if basis != "accrual" && basis != "mta" {
		return nil, errors.New("--basis must be accrual or mta")
	}
	if basis == "mta" && date < "2008-12-24" || basis == "accrual" && date < "2008-12-31" {
		return nil, errors.New("date precedes the supported e-MTA balance period")
	}
	loc, err := time.LoadLocation("Europe/Tallinn")
	if err != nil {
		return nil, errors.New("cannot establish Tallinn date")
	}
	if date > time.Now().In(loc).Format(time.DateOnly) {
		return nil, errors.New("--as-of cannot be in the future")
	}
	p, err := c.openSettlements(company)
	if err != nil {
		return nil, err
	}
	if err = p.data("/claim/balance-query-check", nil); err != nil {
		return nil, err
	}
	result := &BalanceReport{Company: company, AsOf: date, Basis: basis, Currency: "EUR"}
	prefix := "/claim/accrual/tax-period-"
	if basis == "mta" {
		prefix = "/claim/mta-report-closure-"
	}
	q := "?queryDate=" + date
	if err = p.data(prefix+"accounts"+q, &result.Accounts); err != nil {
		return nil, err
	}
	if len(result.Accounts) == 0 {
		return nil, errors.New("e-MTA returned no account balances")
	}
	for _, a := range result.Accounts {
		if a.Type == "" || a.Balance == "" {
			return nil, errors.New("missing e-MTA account type or balance")
		}
	}
	if err = p.data(prefix+"balances"+q, &result.Claims); err != nil {
		return nil, err
	}
	total := new(big.Rat)
	for _, claim := range result.Claims {
		money, ok := new(big.Rat).SetString(string(claim.Balance))
		if claim.ClaimTypeCode == "" || !ok {
			return nil, errors.New("missing e-MTA claim type or balance")
		}
		total.Add(total, money)
	}
	result.ClaimsTotal = total.FloatString(2)
	if basis == "accrual" {
		if err = p.data(prefix+"interest"+q, &result.Interest); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// ClaimsSummary mirrors the dashboard. Its categories can overlap, so use
// the portal's total instead of adding them together.
type ClaimsSummary struct {
	Company     string    `json:"company"`
	Currency    string    `json:"currency"`
	RetrievedAt time.Time `json:"retrievedAt"`
	Groups      struct {
		Due       EUR `json:"paymentDueDateArrivedBalance"`
		Future    EUR `json:"paymentDueDateInFutureBalance"`
		Scheduled EUR `json:"inPaymentScheduleBalance"`
		Contested EUR `json:"claimsContestedAmount"`
		Bailiff   EUR `json:"bailiffClaimsAmount"`
		StateFees EUR `json:"stateFeesAndSecuritiesBalance"`
	} `json:"groupedClaimBalances"`
	Interest struct {
		Total     EUR `json:"totalInterest"`
		Notional  EUR `json:"notionalInterest"`
		Scheduled EUR `json:"scheduledInterest"`
	} `json:"interestAmounts"`
	Total EUR `json:"total"`
}

func (c *Client) CurrentClaims(company string) (*ClaimsSummary, error) {
	p, err := c.openSettlements(company)
	if err != nil {
		return nil, err
	}
	// Dashboard requests use the portal bearer. Verify that session separately
	// before reading totals, which carry no company identifier themselves.
	if err := p.verifyPortalCompany(company, c.session.PrincipalID); err != nil {
		return nil, err
	}
	body, err := p.read("/dashboard-api/client/v1/claims/balances-of-claims-and-liabilities", "application/json")
	if err != nil {
		return nil, err
	}
	var r ClaimsSummary
	if json.Unmarshal(body, &r) != nil {
		return nil, errors.New("invalid e-MTA dashboard response")
	}
	g := r.Groups
	if r.Total == "" || g.Due == "" || g.Future == "" || g.Scheduled == "" || g.Contested == "" || g.Bailiff == "" || g.StateFees == "" || r.Interest.Total == "" || r.Interest.Notional == "" || r.Interest.Scheduled == "" {
		return nil, errors.New("incomplete e-MTA claim totals")
	}
	r.Company = company
	r.Currency = "EUR"
	r.RetrievedAt = time.Now().UTC()
	return &r, nil
}

// Read the identity from the portal, independently of the local keychain.
type portalPrincipal struct {
	ID                  json.Number
	Code, Type, Country string
}

func (p *settlements) portalCompany() (portalPrincipal, error) {
	identity, err := p.read("/customer-portal/client/user", "application/json")
	if err != nil {
		return portalPrincipal{}, err
	}
	var user struct{ Principal portalPrincipal }
	if json.Unmarshal(identity, &user) != nil {
		return portalPrincipal{}, errors.New("invalid e-MTA portal identity")
	}
	return user.Principal, nil
}

func (p *settlements) verifyPortalCompany(company string, principalID int) error {
	who, err := p.portalCompany()
	if err != nil {
		return err
	}
	if who.Code != company || who.Type != "LEGAL" || who.Country != "EE" || who.ID.String() != strconv.Itoa(principalID) {
		return errors.New("e-MTA portal identity does not match the requested company")
	}
	return nil
}
