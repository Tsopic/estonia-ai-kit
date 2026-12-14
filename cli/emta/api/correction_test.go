package api

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/auth"
)

// Synthetic portal fixture. A draft copy has its own declaration, annex
// and recipient identifiers. No route for filing a return is provided.
func TestDividendCorrectionWorkflow(t *testing.T) {
	for _, mode := range []string{"success", "unchanged-annex", "existing-copy", "wrong-company", "unverified-post", "other-period", "changed-recipient", "wrong-final-total", "remaining-error", "changed-balance", "wrong-redirect"} {
		t.Run(mode, func(t *testing.T) {
			const id = "51"
			const draft = "62"
			const orig = declarationRoot + id
			const copyPath = declarationRoot + draft
			const repair = orig + "/repair"
			const save = copyPath + "/appendix7/save"
			const remove = copyPath + "/inf1/delete-row"
			const check = copyPath + "/summary/modify/check"
			const clear = copyPath + "/inf1/delete"
			cleared := false
			var posts []string
			copied := mode == "existing-copy"
			saved, removed := false, false
			h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				p := r.URL.Path
				if r.Method == "POST" {
					posts = append(posts, p)
					switch p {
					case repair:
						if copied || r.FormValue("valik") != "1" || r.FormValue("reason") != "VET" || r.FormValue("_csrf") != "test" || r.FormValue("doConfirmation") != "" {
							t.Error("wrong repair form")
						}
						copied = true
						http.Redirect(w, r, copyPath+"/summary/modify/", 302)
						return
					case save:
						b, _ := io.ReadAll(r.Body)
						if !copied || saved || r.URL.Query().Get("id") != "81" || r.Header.Get("X-XSRF-TOKEN") != "example" || !strings.Contains(string(b), `"c7008_DivKokku":null`) || !strings.Contains(string(b), `"c7040_Equity":5000.00`) {
							t.Error("incorrect draft-only save")
						}
						if mode == "unverified-post" {
							http.Redirect(w, r, "/unknown", 307)
							return
						}
						saved = mode != "unchanged-annex"
					case check:
						if !removed || r.FormValue("_csrf") != "test" || r.FormValue("doConfirmation") != "" {
							t.Error("wrong validation form")
						}
						if mode == "wrong-redirect" {
							http.Redirect(w, r, "/unknown", 302)
							return
						}
						http.Redirect(w, r, copyPath+"/summary/modify/?modifying=true", 302)
						return
					case clear:
						if !removed || cleared || r.URL.Query().Get("id") != "85" {
							t.Error("unexpected empty form removal")
						}
						cleared = true
					case remove:
						if !saved || removed || r.URL.Query().Get("id") != "93" {
							t.Error("unexpected row removal")
						}
						removed = true
					default:
						t.Errorf("unexpected POST %s", p)
					}
					io.WriteString(w, `{"ok":true}`)
					return
				}
				if r.Method != "GET" {
					t.Errorf("unexpected method %s", r.Method)
				}
				hdr := formHeader
				d := strings.HasPrefix(p, copyPath+"/")
				if d {
					if !copied {
						t.Error("read before copy")
					}
					hdr = strings.Replace(hdr, "Esitatud", "Pooleli", 1)
					if mode == "other-period" {
						hdr = strings.Replace(hdr, ">2<", ">3<", 1)
					}
				}
				if p == "/tsd2/client/declarations/2026" {
					if mode == "wrong-company" {
						hdr = strings.Replace(hdr, "12345678", "87654321", 1)
					}
					fmt.Fprint(w, hdr, `<table><tr><td>12</td><td>TSD</td><td></td><td>2026</td><td>2</td><td></td><td>Esitatud</td><td><a href="`+orig+`/summary/show/">view</a><a href="`+repair+`/">copy</a></td></tr>`)
					if copied {
						fmt.Fprint(w, `<tr><td></td><td>TSD</td><td></td><td>2026</td><td>2</td><td></td><td>Pooleli</td><td><a href="`+copyPath+`/summary/modify/">modify</a></td></tr>`)
					}
					fmt.Fprint(w, "</table>")
					return
				}
				fmt.Fprint(w, hdr)
				s, a, _ := dividendFixture()
				if d && saved {
					for _, i := range []int{1, 2, 3, 4} {
						a[i][2] = "0,00"
					}
					if cleared && mode == "changed-balance" {
						for _, row := range a[1:] {
							if row[0] == "7040" {
								row[2] = "1,00"
							}
						}
					}
					s.Lines[1].Amount = "0,00"
					if mode != "wrong-final-total" {
						s.Lines[5].Amount = "37,10"
					}
				}
				switch p {
				case repair + "/":
					fmt.Fprint(w, `<form action="`+repair+`" method="post"><input type="hidden" name="_csrf" value="test"><label><input name="valik" type="radio" value="1">Soovin parandada kinnitatud deklaratsiooni, moodustan uue versiooni võttes aluseks kinnitatud deklaratsiooni</label><select name="reason"><option value="VET">Väljamakset tegelikult ei toimunud</option></select></form>`)
				case orig + "/summary/show/", copyPath + "/summary/show/", copyPath + "/summary/modify/":
					fmt.Fprint(w, `<a href="../../appendix7/show/">view</a><a href="../../inf1/show/">view</a>
   <form id="linkSubmitForm"><input type="hidden" name="_csrf" value="test"></form><button id="summaryCheckDeclaration" type="button">Uuenda ja kontrolli</button><script>var link="`+check+`";</script><form id="SummaryForm" action="`+copyPath+`/summary/modify"></form><select name="reasonCode"><option selected value="VET">VET</option></select>
   <a href="`+copyPath+`/appendix7/modify/">modify</a><a href="`+copyPath+`/inf1/modify/">modify</a><table>`)
					for _, l := range s.Lines {
						v := l.Amount
						if v == "" {
							v = "0,00"
						}
						fmt.Fprintf(w, `<tr><td class="type"><b>%s</b></td><td class="right">%s</td></tr>`, l.Code, v)
					}
					fmt.Fprint(w, "</table>")
				case orig + "/appendix7/show/", copyPath + "/appendix7/show/":
					fmt.Fprint(w, "<table>")
					for _, row := range a[1:] {
						fmt.Fprintf(w, "<tr><td>%s</td><td>%s</td></tr>", row[0], row[2])
					}
					fmt.Fprint(w, "</table>")
				case orig + "/inf1/show/", copyPath + "/inf1/show/":
					fmt.Fprint(w, `<table id="Inf1Table1"><thead><tr><th>13000</th><th>13010</th><th>13020</th><th>13050</th><th>13060</th></tr></thead><tbody class="group viewing"><tr><td><input name="c13000_EstRegkood" value="00000000000"></td><td></td><td>Example</td><td>DK</td><td>1 234,56</td></tr></table>`)
				case copyPath + "/appendix7/modify/":
					fmt.Fprint(w, `<form id="l7-form"><input type="hidden" name="id" value="81"><button id="saveAppendix"></button>
   <div id="Appendix7Form1"><input name="c7008_DivKokku" data-type="number" value="1 234,56"></div>
   <div id="Appendix7Form1a"><input disabled name="c7040_Equity" data-type="number" value="5 000,00"></div>
   <div id="Appendix7Form1b"></div><div id="Appendix7Form2"></div><table id="Appendix7Table1c"><tbody class="total-line-group"></tbody></table></form>`)
				case copyPath + "/inf1/modify/":
					if cleared && mode == "remaining-error" {
						fmt.Fprint(w, `<div class="alert-danger">unresolved</div>`)
					}
					if removed && !cleared {
						fmt.Fprint(w, `<div class="alert-danger">INF1.1E</div>`)
					}
					fmt.Fprint(w, `<form id="inf1-form"><input type="hidden" name="id" value="85"><button name="doDelete" id="deleteAppendix">Kustuta INF1</button><input name="c13075_KpTmKokku" value="0,00"><input name="c13080_Osatahtsus" value=""><button id="saveAppendix"></button><table id="Inf1Table1"><tbody class="template group viewing"></tbody>`)
					if !removed {
						rowID := "93"
						if mode == "changed-recipient" && saved {
							rowID = "97"
						}
						fmt.Fprint(w, `<tbody class="group viewing"><tr><td><input name="id" type="hidden" value="`+rowID+`"><input name="c13000_EstRegkood" value="00000000000"><input name="c13060_VmSumma" value="1234,56"><select name="c13050_VmValiKood"><option selected value="DK">DK</option></select></td></tr></tbody>`)
					}
					fmt.Fprint(w, `</table></form>`)
				default:
					t.Errorf("unexpected read %s", p)
				}
			})
			srv := httptest.NewServer(h)
			defer srv.Close()
			prev := baseURL
			baseURL = srv.URL
			defer func() { baseURL = prev }()
			jar, _ := cookiejar.New(nil)
			u, _ := url.Parse(srv.URL)
			jar.SetCookies(u, []*http.Cookie{{Name: "XSRF-TOKEN", Value: "example"}})
			c := NewClient(&auth.Session{CompanyCode: "12345678", Client: &http.Client{Jar: jar}})
			c.initialized = true
			call := func(d string, create, apply bool) (*DividendCorrection, error) {
				return c.PrepareDividendCorrection(id, "2026-02", "1234.56", d, create, apply, false)
			}
			plan, err := call("", false, false)
			if len(posts) != 0 {
				t.Fatal("preview wrote")
			}
			if mode == "existing-copy" || mode == "wrong-company" {
				if err == nil {
					t.Fatal("unsafe preview")
				}
				return
			}
			if err != nil || plan.State != "preview" {
				t.Fatalf("preview %v %v", plan, err)
			}
			cp, err := call("", true, false)
			if mode == "other-period" {
				if err == nil || len(posts) != 1 {
					t.Fatal("accepted incorrect period")
				}
				return
			}
			if err != nil || cp.DraftID != draft {
				t.Fatalf("copy %v %v", cp, err)
			}
			if _, err = call("", true, false); err == nil || len(posts) != 1 {
				t.Fatal("allowed duplicate")
			}
			if _, err = call(draft, false, false); err != nil || len(posts) != 1 {
				t.Fatalf("inspect draft: %v", err)
			}
			done, err := call(draft, false, true)
			want := []string{repair, save}
			switch mode {
			case "success", "remaining-error", "changed-balance":
				want = append(want, remove, check, clear, check)
			case "wrong-redirect":
				want = append(want, remove, check)
			case "wrong-final-total":
				want = append(want, remove)
			}
			if !reflect.DeepEqual(posts, want) {
				t.Fatalf("wrong posts %v (err %v)", posts, err)
			}
			if mode == "success" {
				if err != nil || done.State != "draft_verified_not_submitted" {
					t.Fatalf("update %v %v", done, err)
				}
			} else if err == nil {
				t.Fatal("failed to report unverified outcome")
			}
		})
	}
}

func TestDraftRecipientChecksUnmaskedIdentity(t *testing.T) {
	const page = `<form id="inf1-form"><input type="hidden" name="id" value="81"><button id="saveAppendix"></button>
 <table id="Inf1Table1"><tbody class="group viewing"><tr><td>
 <input name="id" value="23"><input name="c13000_EstRegkood" value="00000000001">
 <input name="c13060_VmSumma" value="10,00"><select name="c13050_VmValiKood"><option selected value="DK">DK</option></select>
 </td></tr></tbody></table></form>`
	_, err := draftRecipient([]byte(page), &DividendPlan{Amount: "10.00"}, "00000000000")
	if err == nil || strings.Contains(err.Error(), "00000000") {
		t.Fatal("different identity accepted or revealed")
	}
}

func TestDraftInListBeforeRegistration(t *testing.T) {
	page := formHeader + `<table><tbody><tr><td><div></div></td><td><div>TSD</div></td><td></td>
<td><div>2026</div></td><td><div>2</div></td><td><div></div></td><td><div>Pooleli</div></td>
<td><div>Elektroonselt</div></td><td><a href="/tsd2/client/declaration/62/summary/show/">view</a></td></tr></tbody></table>`
	list, err := parseTSDList(page, "12345678")
	if err != nil || len(list.Declarations) != 1 || list.Declarations[0].DeclarationID != "62" || list.Declarations[0].Status != "Pooleli" {
		t.Fatalf("missing draft: %v %v", list, err)
	}
}

func TestClearOnlyEmptyINF1(t *testing.T) {
	const page = `<form id="inf1-form"><input type="hidden" name="id" value="85"><button name="doDelete" id="deleteAppendix">Kustuta INF1</button><input name="c13075_KpTmKokku" value="0,00"><input name="c13080_Osatahtsus" value=""><button id="saveAppendix"></button><table id="Inf1Table1"><tbody class="template group viewing"></tbody></table></form>`
	for _, change := range [][2]string{{"0,00", "1,00"}, {"0,00", "?"}, {"template group", "group"}, {"template group", "other"}, {"</form>", `<ul class="pagination"><li>2</li></ul></form>`}, {"doDelete", "unknown"}} {
		if _, err := emptyINF1([]byte(strings.Replace(page, change[0], change[1], 1))); err == nil {
			t.Errorf("accepted invalid empty form %v", change)
		}
	}
}
