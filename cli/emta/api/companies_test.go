package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/auth"
)

const companyJSON = `{"principalPersonId":57,"principalPersonCode":"87654321","principalPersonType":"LEGAL","principalPersonCountry":"EE","principalPersonName":"Example\nCompany"}`

func switchingClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	prior := baseURL
	baseURL = srv.URL
	t.Cleanup(func() { srv.Close(); baseURL = prior })
	return NewClient(&auth.Session{PrincipalID: 42, CompanyCode: "12345678", Client: srv.Client(), AccessToken: "test"})
}

func TestCompanyListAndSwitch(t *testing.T) {
	active := 42
	changes := 0
	c := switchingClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/customer-portal/client/user":
			code := "12345678"
			if active == 57 {
				code = "87654321"
			}
			fmt.Fprintf(w, `{"principal":{"id":%d,"code":"%s","type":"LEGAL","country":"EE"}}`, active, code)
		case "/wfm-api/client/v1/principals":
			if r.Header.Get("X-Principal-Person-Id") != fmt.Sprint(active) {
				t.Error("wrong list principal")
			}
			fmt.Fprintf(w, `[%s,{"principalPersonId":5,"principalPersonCode":"87654321","principalPersonCountry":"EE","principalPersonType":"NATURAL"},%s]`, companyJSON, strings.Replace(companyJSON, `"EE"`, `"FI"`, 1))
		case "/wfm-api/client/v1/principal":
			var body struct{ PrincipalPersonID int }
			if r.Method != "PUT" || r.Header.Get("X-Principal-Person-Id") != "42" || json.NewDecoder(r.Body).Decode(&body) != nil || body.PrincipalPersonID != 57 {
				t.Error("wrong change request")
			}
			changes++
			fmt.Fprintf(w, `{"redirectUrl":"%s/wfm-api/redirect/client/v2/validate"}`, baseURL)
		case "/wfm-api/redirect/client/v2/validate":
			if r.Header.Get("Authorization") != "" || r.URL.Query().Get("redirect_uri") != baseURL+"/customer-portal/client/taxes" {
				t.Error("bad validation request")
			}
			http.Redirect(w, r, "/v1/authorize", 303)
		case "/v1/authorize":
			active = 57
			http.Redirect(w, r, "/customer-portal/client/taxes", 303)
		case "/customer-portal/client/taxes":
			w.WriteHeader(200)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})
	companies, err := c.Companies()
	if err != nil || len(companies) != 1 || companies[0].Name != "Example Company" || changes != 0 {
		t.Fatal("company listing", err, companies)
	}
	for range 2 {
		row, err := c.SelectCompany("87654321")
		if err != nil || row.Code != "87654321" || c.session.PrincipalID != 57 || c.session.CompanyCode != row.Code {
			t.Fatal("switch", err)
		}
	}
	if changes != 1 {
		t.Error("reselected active company")
	}
}

func TestCompanySwitchRejectsUnverifiedSelection(t *testing.T) {
	for _, tc := range []struct {
		name, people, redirect string
		status, puts           int
	}{
		{"unknown", "[]", "", 200, 0},
		{"ambiguous", "[" + companyJSON + "," + companyJSON + "]", "", 200, 0},
		{"stale", "[" + companyJSON + "]", "", 200, 1},
		{"conflict", "[" + companyJSON + "]", "", 409, 1},
		{"denied", "[" + companyJSON + "]", "", 403, 1},
		{"unexpected redirect", "[" + companyJSON + "]", "/other", 200, 1},
		{"expired", "", "", 401, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			puts := 0
			c := switchingClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/customer-portal/client/user":
					fmt.Fprint(w, `{"principal":{"id":"42","code":"12345678","country":"EE","type":"LEGAL"}}`)
				case "/wfm-api/client/v1/principals":
					if tc.people == "" {
						w.WriteHeader(401)
						return
					}
					fmt.Fprint(w, tc.people)
				case "/wfm-api/client/v1/principal":
					puts++
					w.WriteHeader(tc.status)
					if tc.redirect != "" {
						fmt.Fprintf(w, `{"redirectUrl":"%s%s"}`, baseURL, tc.redirect)
					}
				default:
					t.Error("followed unexpected redirect")
				}
			})
			if _, err := c.SelectCompany("87654321"); err == nil || puts != tc.puts || c.session.PrincipalID != 42 || c.session.CompanyCode != "12345678" {
				t.Fatalf("unverified company accepted or unexpected PUT count %d", puts)
			}
		})
	}
}
