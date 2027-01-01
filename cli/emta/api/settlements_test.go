package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/auth"
)

const sampleCompany = "12345678"
const sampleUser = `{"ok":true,"data":{"principal":{"principalCode":"12345678","principalId":42,"principalPersonType":"LEGAL"}}}`

func settlementClient(t *testing.T, user string, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("unexpected method %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json;charset=utf-8")
		switch r.URL.Path {
		case settlementsPage, settlementsAPI + "/session-user-token":
			if r.Header.Get("Authorization") != "" {
				t.Error("unexpected bearer during bootstrap")
			}
			if r.URL.Path == settlementsPage {
				w.Header().Set("Content-Type", "text/html")
				fmt.Fprint(w, "<html></html>")
			} else {
				fmt.Fprint(w, `{"accessToken":"fixture"}`)
			}
			return
		}
		token := "Bearer fixture"
		if r.URL.Path == "/customer-portal/client/user" || strings.HasPrefix(r.URL.Path, "/dashboard-api/") {
			token = "Bearer dashboard"
		}
		if r.Header.Get("Authorization") != token || r.Header.Get("X-Principal-Person-Id") != "42" {
			t.Error("wrong application or principal")
		}
		if r.URL.Path == settlementsAPI+"/session-user" {
			fmt.Fprint(w, user)
			return
		}
		handler(w, r)
	}))
	orig := baseURL
	baseURL = srv.URL
	t.Cleanup(func() { srv.Close(); baseURL = orig })
	return NewClient(&auth.Session{PrincipalID: 42, CompanyCode: sampleCompany, AccessToken: "dashboard", Client: srv.Client()})
}

func TestDatedBalance(t *testing.T) {
	for _, basis := range []string{"accrual", "mta"} {
		t.Run(basis, func(t *testing.T) {
			prefix := settlementsAPI + "/claim/accrual/tax-period-"
			if basis == "mta" {
				prefix = settlementsAPI + "/claim/mta-report-closure-"
			}
			c := settlementClient(t, sampleUser, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == settlementsAPI+"/claim/balance-query-check" {
					fmt.Fprint(w, `{"ok":true,"data":null}`)
					return
				}
				if r.URL.Query().Get("queryDate") != "2025-12-31" {
					t.Error("wrong balance date")
				}
				switch r.URL.Path {
				case prefix + "accounts":
					fmt.Fprint(w, `{"data":[{"prepayAccountTypeCode":"E","balance":3.4}],"ok":true,"total":1}`)
				case prefix + "balances":
					fmt.Fprint(w, `{"data":[{"claimTypeCode":"A","balance":120.12},{"claimTypeCode":"B","balance":-0.09}],"ok":true,"total":2}`)
				case prefix + "interest":
					if basis != "accrual" {
						t.Error("MTA view has no separate interest")
					}
					fmt.Fprint(w, `{"ok":true,"data":0.01}`)
				default:
					t.Errorf("unexpected route %s", r.URL.Path)
				}
			})
			b, err := c.Balance(sampleCompany, "2025-12-31", basis)
			if err != nil {
				t.Fatal(err)
			}
			if b.Accounts[0].Balance != "3.40" || b.ClaimsTotal != "120.03" || b.AsOf != "2025-12-31" || b.Basis != basis {
				t.Fatal("incorrect balance")
			}
			if (basis == "mta" && b.Interest != "") || (basis == "accrual" && b.Interest != "0.01") {
				t.Fatal("incorrect interest")
			}
		})
	}
}

func TestSettlementsRejectWrongCompany(t *testing.T) {
	for _, u := range []string{strings.Replace(sampleUser, sampleCompany, "87654321", 1), strings.Replace(sampleUser, "42", "41", 1), strings.Replace(sampleUser, "LEGAL", "NATURAL", 1)} {
		c := settlementClient(t, u, func(w http.ResponseWriter, r *http.Request) { t.Error("queried account before verifying identity") })
		if _, err := c.CurrentClaims(sampleCompany); err == nil {
			t.Fatal("accepted wrong company")
		}
	}
}

func TestCurrentClaimsUsesDashboardTotal(t *testing.T) {
	c := settlementClient(t, sampleUser, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/customer-portal/client/user" {
			fmt.Fprint(w, `{"principal":{"id":"42","code":"12345678","country":"EE","type":"LEGAL"}}`)
			return
		}
		if r.URL.Path != "/dashboard-api/client/v1/claims/balances-of-claims-and-liabilities" {
			t.Error("wrong dashboard endpoint")
		}
		fmt.Fprint(w, `{"groupedClaimBalances":{"bailiffClaimsAmount":0,"claimsContestedAmount":1,"inPaymentScheduleBalance":2,"paymentDueDateArrivedBalance":10,"paymentDueDateInFutureBalance":5,"stateFeesAndSecuritiesBalance":0},"interestAmounts":{"totalInterest":0.09,"notionalInterest":0.09,"scheduledInterest":0},"total":15}`)
	})
	r, err := c.CurrentClaims(sampleCompany)
	if err != nil || r.Total != "15.00" || r.Interest.Notional != "0.09" || r.Groups.Future != "5.00" {
		t.Fatalf("incorrect dashboard result: %v", err)
	}
}

func TestStatementReadsAndPDF(t *testing.T) {
	c := settlementClient(t, sampleUser, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == settlementsAPI+"/prepay/account/all" {
			fmt.Fprint(w, `{"ok":true,"total":2,"data":[{"prepayAccountId":1,"prepayAccountTypeCode":"E"},{"prepayAccountId":2,"prepayAccountTypeCode":"R"}]}`)
			return
		}
		q := r.URL.Query()
		if q.Get("accountId") != "2" || q.Get("transactionStartDate") != "2025-01-01" || q.Get("transactionEndDate") != "2025-12-31" || q.Get("direction") != "B" {
			t.Error("wrong statement filter")
		}
		switch r.URL.Path {
		case settlementsAPI + transactionsPath + "search":
			fmt.Fprint(w, `{"ok":true,"total":1,"data":[{"transactionDate":"2025-12-31","transactionTypeCode":"TEST","amount":-20.1,"description":"Example"}]}`)
		case settlementsAPI + transactionsPath + "pdf":
			w.Header().Set("Content-Type", "application/pdf")
			w.Write([]byte("%PDF-1.7\n%%EOF\n"))
		default:
			t.Error("unexpected statement route")
		}
	})
	s, err := c.Statement(sampleCompany, "R", "2025-01-01", "2025-12-31")
	if err != nil || len(s.Transactions) != 1 || s.Transactions[0].Amount != "-20.10" || s.Transactions[0].Kind != "unknown" || s.Account != "R" {
		t.Fatalf("incorrect statement: %v", err)
	}
	if _, err = c.StatementPDF(sampleCompany, "R", "2025-01-01", "2025-12-31"); err != nil {
		t.Fatal(err)
	}
}

func TestStatementRefusesIncompleteData(t *testing.T) {
	for _, body := range []string{
		`{"ok":false,"data":[],"total":0}`,
		`{"ok":true,"data":null,"total":0}`,
		`{"ok":true,"data":[],"total":1}`,
		`{"ok":true,"data":[{"transactionDate":"2025-01-01","amount":null}],"total":1}`,
		`{"ok":true,"data":[{"transactionDate":"2025-01-01","amount":1.234}],"total":1}`,
		`{"ok":true,"data":[{"transactionDate":"2024-12-31","amount":12}],"total":1}`,
	} {
		c := settlementClient(t, sampleUser, func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/all") {
				fmt.Fprint(w, `{"ok":true,"total":1,"data":[{"prepayAccountId":1,"prepayAccountTypeCode":"E"}]}`)
				return
			}
			fmt.Fprint(w, body)
		})
		if _, err := c.Statement(sampleCompany, "E", "2025-01-01", "2025-12-31"); err == nil {
			t.Error("accepted invalid statement")
		}
	}
}

func TestDashboardPrincipalMismatch(t *testing.T) {
	c := settlementClient(t, sampleUser, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/customer-portal/client/user" {
			t.Error("requested dashboard despite principal mismatch")
		}
		fmt.Fprint(w, `{"principal":{"id":43,"code":"12345678","country":"EE","type":"LEGAL"}}`)
	})
	if _, err := c.CurrentClaims(sampleCompany); err == nil {
		t.Fatal("accepted wrong dashboard principal")
	}
}

func TestStatementDayInTallinn(t *testing.T) {
	for stamp, want := range map[string]string{"2025-12-31T22:30:00.123Z": "2026-01-01", "2025-12-31T22:30:00.123": "2025-12-31", "2025-12-31Tbad": ""} {
		if got := transactionDay(stamp); got != want {
			t.Errorf("%s became %q, want %q", stamp, got, want)
		}
	}
}

func TestBalanceRequiresSuccessfulPreflight(t *testing.T) {
	for _, body := range []string{`{"ok":true}`, `{"ok":true,"data":false}`, `{"ok":false,"data":null}`} {
		c := settlementClient(t, sampleUser, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != settlementsAPI+"/claim/balance-query-check" {
				t.Error("unexpected query after failed preflight")
			}
			fmt.Fprint(w, body)
		})
		if _, err := c.Balance(sampleCompany, "2025-12-31", "accrual"); err == nil {
			t.Error("accepted invalid preflight")
		}
	}
}
