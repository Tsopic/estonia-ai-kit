package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestINF14Command(t *testing.T) {
	path := filepath.Join(t.TempDir(), "annual.xml")
	data := []byte(`<inf14><regKood>12345678</regKood><aasta>2026</aasta><c22200_kulud_kokku>100</c22200_kulud_kokku><c22210_tootajate_arv>2</c22210_tootajate_arv></inf14>`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"check", "submit"} {
		cmd := newINF14Command()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{op, "--company", "12345678", "--year", "2026", "--file", path})
		err := cmd.Execute()
		if op == "check" && (err != nil || !strings.Contains(out.String(), `"expenses_eur":"100"`)) {
			t.Fatalf("invalid check: %v %s", err, out.String())
		}
		if op == "submit" && (err == nil || !strings.Contains(err.Error(), "draft-id")) {
			t.Fatalf("missing draft did not stop submit: %v", err)
		}
	}
}
