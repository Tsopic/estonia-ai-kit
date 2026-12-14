package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnnexLinkRequiresSameDeclarationAndView(t *testing.T) {
	const base = "https://maasikas.emta.ee/tsd2/client/declaration/42/"
	for _, href := range []string{"https://other.invalid/tsd2/client/declaration/42/annex/7/show/", "//other.invalid/tsd2/client/declaration/42/annex/7/show/", "/tsd2/client/declaration/99/annex/7/show/", "../../annex/7/edit/", "../../annex/7/show/?action=submit", "../../inf1/show/", "../../annex/7/show/%2f"} {
		if _, err := annexURL([]byte(`<a href="`+href+`">test</a>`), base+"summary/show/", "42", "annex7"); err == nil {
			t.Errorf("accepted %q", href)
		}
	}
	if _, err := annexURL([]byte(`<a href="../../annex7/show/"></a><a href="../../lisa7/show/"></a>`), base+"summary/show/", "42", "annex7"); err == nil {
		t.Fatal("ambiguous link accepted")
	}
}

func TestAnnexReadsOnlyAdvertisedShowLink(t *testing.T) {
	for _, redirect := range []bool{false, true} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" {
				t.Error("unexpected write")
			}
			switch r.URL.Path {
			case "/tsd2/client/declaration/42/summary/show/":
				ioString := `<a href="../../annex/7/show/">Lisa 7</a>`
				w.Write([]byte(ioString))
			case "/tsd2/client/declaration/42/annex/7/show/":
				if redirect {
					http.Redirect(w, r, "/other", 302)
					return
				}
				w.Write([]byte(`<table><tr><td>7008</td><td>200,00</td></tr></table>`))
			default:
				t.Errorf("unexpected path %s", r.URL.Path)
			}
		}))
		c, _ := testClient(t, 200)
		baseURL = srv.URL
		c.initialized = true
		rows, err := c.GetAnnex("42", "annex7")
		if redirect && err == nil {
			t.Fatal("followed redirect")
		}
		if !redirect && (err != nil || len(rows) != 2 || rows[1][1] != "" || rows[1][2] != "200,00") {
			t.Fatalf("rows %v, err %v", rows, err)
		}
		if _, err := c.GetAnnex("../42", "annex7"); err == nil {
			t.Fatal("accepted invalid id")
		}
		srv.Close()
	}
}

func TestPrincipalFailureStopsBeforeTSD(t *testing.T) {
	c, calls := testClient(t, 200, 403)
	if c.ensureSession() == nil || len(*calls) != 1 || c.initialized {
		t.Fatal("read after failed selection")
	}
}

func TestSummaryMissingAndGroupedAmounts(t *testing.T) {
	page := `<span id="declarationYear">2026</span><span id="declarationMonth">08</span><td class="type"><b>114</b></td><td class="right">1&nbsp;234,56</td>`
	s, err := parseTSDSummary(page)
	if err != nil || s.Lines[0].Amount != "1 234,56" {
		t.Fatalf("amount lost: %v %v", s, err)
	}
	if _, err := parseTSDSummary("login"); err == nil {
		t.Fatal("unknown page accepted")
	}
	if _, err := parseTSDList("login"); err == nil {
		t.Fatal("unknown page accepted")
	}
	if _, err := parseTSDList(strings.Repeat("x", 300)); err == nil {
		t.Fatal("unrecognized table accepted")
	}
}

func TestPrincipalRequestsRejectRedirects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/other" {
			t.Error("followed redirect with session headers")
			return
		}
		http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	c, _ := testClient(t, 200)
	baseURL = srv.URL
	if _, err := c.FetchPrincipals(); err == nil {
		t.Fatal("accepted redirected principal list")
	}
	if err := c.setPrincipalWithToken(42); err == nil {
		t.Fatal("accepted redirected principal selection")
	}
}
