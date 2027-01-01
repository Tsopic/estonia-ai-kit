package api

import (
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

const infExport = "\ufeff" + `<?xml version="1.0" encoding="UTF-8"?><inf14><aasta>2026</aasta><inf14_auto_list/><c22200_kulud_kokku>400</c22200_kulud_kokku><c22210_tootajate_arv>2</c22210_tootajate_arv><inf14_koolitus_list/><kvartal>4</kvartal><inf14_laen_list/><regKood>12345678</regKood></inf14>`

func TestINF14Filing(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const base = infList + "73/"
	for _, tc := range []struct {
		name      string
		wantCalls int32
		ok        bool
	}{
		{"file", 1, true}, {"lost response", 1, true}, {"already filed", 0, true}, {"foreign session", 0, false},
		{"different draft", 0, false}, {"other taxpayer", 0, false}, {"wrong export", 0, false},
		{"extra section", 0, false}, {"other quarter", 0, false}, {"disabled", 0, false}, {"wrong action", 0, false},
		{"failed confirmation", 1, false}, {"changed after filing", 1, false}, {"foreign redirect", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			c := infTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				if r.Method != "GET" || r.URL.RawQuery != "" {
					t.Error("unexpected request")
				}
				status := infDraft
				if tc.name == "already filed" || calls.Load() > 0 && tc.name != "failed confirmation" {
					status = infFiled
				}
				switch r.URL.Path {
				case infList + "2026":
					if tc.name == "foreign redirect" {
						http.Redirect(w, r, "https://invalid.example/path", 302)
						return
					}
					actions := `<a href="` + base + `view/" title="View"></a>`
					if status == infDraft {
						actions += `<a href="` + base + `edit/" title="Edit"></a>`
					}
					row := `<tr><td>394</td><td></td><td>01.01.2027</td><td>2026</td><td>4</td><td></td><td>` + status + `</td><td></td><td>` + actions + `</td></tr>`
					fmt.Fprint(w, strings.Replace(infTable, infEmpty, row, 1))
				case base + "view/", base + "edit/":
					taxpayer := "Example 12345678"
					if tc.name == "other taxpayer" && r.URL.Path == base+"edit/" {
						taxpayer = "Other 12345679"
					}
					spans := []string{"Form INF14", "|", "Taxpayer:", taxpayer, "|", "Year:", "2026", "Quarter of a year:", "4", "|", "Status:", status}
					fmt.Fprint(w, infParty+`<form id="decl-form"><input id="id" value="73"><div class="well well-sm pull-left bold header"><span>`+strings.Join(spans, "</span><span>")+`</span></div>`)
					if r.URL.Path == base+"view/" {
						fmt.Fprint(w, `<a id="export" href="`+base+`view/export"></a>`)
					} else {
						action := base + "edit/confirmCheck"
						if tc.name == "wrong action" {
							action = infList + "74/edit/confirmCheck"
						}
						class := "btn"
						if tc.name == "disabled" {
							class += " disabled"
						}
						fmt.Fprint(w, `<a class="`+class+`" id="confirmCheck" href="`+action+`">Confirm</a>`)
					}
					fmt.Fprint(w, `</form>`)
				case base + "view/export":
					w.Header().Set("Content-Type", "text/xml")
					data := infExport
					switch tc.name {
					case "extra section":
						data = strings.Replace(data, "<inf14_auto_list/>", "<inf14_auto_list><inf14_auto/></inf14_auto_list>", 1)
					case "other quarter":
						data = strings.Replace(data, ">4<", ">2<", 1)
					case "wrong export", "changed after filing":
						if tc.name == "wrong export" || calls.Load() > 0 {
							data = strings.Replace(data, ">400<", ">410<", 1)
						}
					}
					fmt.Fprint(w, data)
				case base + "edit/confirmCheck":
					calls.Add(1)
					if tc.name == "lost response" {
						panic(http.ErrAbortHandler)
					}
					http.Redirect(w, r, infList+"2026", 303)
				default:
					t.Error("unexpected path")
				}
			})
			if tc.name == "foreign session" {
				c.session.CompanyCode = "87654321"
			}
			id := "73"
			if tc.name == "different draft" {
				id = "74"
			}
			result, err := c.SubmitINF14([]byte(inf14SyntheticXML), "12345678", "2026", id)
			if (err == nil) != tc.ok || calls.Load() != tc.wantCalls {
				t.Fatalf("calls=%d result=%+v err=%v", calls.Load(), result, err)
			}
			if tc.ok && (result.Status != infFiled || result.Registration != "394" || result.ID != id) {
				t.Fatalf("incorrect receipt %+v", result)
			}
		})
	}
}

func TestINF14SingleWriter(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	release, err := lockINF14()
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	c := infTestClient(t, func(_ http.ResponseWriter, _ *http.Request) { t.Error("contacted portal with local lock held") })
	if _, err = c.ImportINF14([]byte(inf14SyntheticXML), "12345678", "2026"); err == nil {
		t.Error("imported concurrently")
	}
	if _, err = c.SubmitINF14([]byte(inf14SyntheticXML), "12345678", "2026", "73"); err == nil {
		t.Error("submitted concurrently")
	}
}
