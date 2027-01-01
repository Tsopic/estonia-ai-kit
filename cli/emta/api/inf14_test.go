package api

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/auth"
)

const infParty = `<li><span class="header__label">Represented person</span><div>Example</div><div>12345678</div></li>`
const infEmpty = `<tr><td colspan="8">No records</td></tr>`
const infTable = infParty + `<h1>INF14</h1><select id="yearSelect"><option value="2026" selected>2026</option></select>
<table class="table content-table">` + infEmpty + `<thead><tr><th>Reg code</th><th>Due date</th><th>Registration date</th><th>Year</th><th>Quarter</th><th>Information</th><th>Status</th><th></th><th></th></tr></thead><tbody></tbody></table>
<button id="addNewDeclarationFromXml" data-target="#import-xml"></button><form id="newDeclarationFormFromXml" method="post" enctype="multipart/form-data"><input type="file"></form>
<script>$('#import-xml').dataImport('doXmlImport', thTexts);</script>`

func infTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	old := baseURL
	baseURL = srv.URL
	t.Cleanup(func() { baseURL = old })
	return NewClient(&auth.Session{CompanyCode: "12345678", PrincipalID: 55, Client: srv.Client()})
}

func TestINF14Upload(t *testing.T) {
	for _, tc := range []struct {
		name, from, to string
		wantPost       bool
	}{
		{"empty", "", "", true}, {"company", "12345678", "87654321", false}, {"year", "2026", "2025", false}, {"unknown", infEmpty, "", false},
		{"existing", infEmpty, "<tr><td>12</td><td></td><td></td><td>2026</td><td></td><td></td><td>Submitted</td><td></td><td></td></tr>", false},
		{"action", "doXmlImport", "other", false}, {"denied", "<button", "<button disabled", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := infTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != infList+"2026" || r.Header.Get("Authorization") != "" {
					t.Error("wrong endpoint or credentials")
				}
				if r.Method == "GET" {
					w.Header().Set("Content-Type", "text/html")
					fmt.Fprint(w, strings.Replace(infTable, tc.from, tc.to, 1))
					return
				}
				calls++
				if r.Method != "POST" || r.URL.RawQuery != "doXmlImport" {
					t.Error("unexpected write")
				}
				f, _, err := r.FormFile("0")
				if err != nil {
					t.Error(err)
					return
				}
				defer f.Close()
				b, _ := io.ReadAll(f)
				if string(b) != inf14SyntheticXML {
					t.Error("XML changed")
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"ok":true,"data":null}`)
			})
			f, _ := ParseINF14([]byte(inf14SyntheticXML), "12345678", "2026")
			err := (infPortal{c, f}).upload([]byte(inf14SyntheticXML))
			if (err == nil) != tc.wantPost || (calls == 1) != tc.wantPost || calls > 1 {
				t.Fatalf("posts %d error %v", calls, err)
			}
		})
	}
}
