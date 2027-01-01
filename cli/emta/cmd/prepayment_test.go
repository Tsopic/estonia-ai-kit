package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepaymentOffline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "example.csv")
	if err := os.WriteFile(path, []byte("Date;Amount\n2025-02-01;4.15\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--json"}, {"--company", "12345678"}, {"--account", "E"}, {"--pdf", "x.pdf"}} {
		cmd := prepaymentCommand()
		var b bytes.Buffer
		cmd.SetOut(&b)
		cmd.SetErr(&b)
		cmd.SetArgs(append([]string{"--file", path}, args...))
		err := cmd.Execute()
		if args[0] == "--json" {
			if err != nil || !strings.Contains(b.String(), `"amount": "4.15"`) {
				t.Fatal("local statement failed")
			}
		} else if err == nil || !strings.Contains(err.Error(), "group") {
			t.Fatal("mixed file and online flags accepted")
		}
	}
}

func TestPrivateStatementFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "statement.pdf")
	if err := saveStatement(path, []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := saveStatement(path, []byte("second")); err == nil {
		t.Fatal("overwrote existing statement")
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm()&0077 != 0 {
		t.Fatal("statement not private")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "first" {
		t.Fatal("existing data changed")
	}
}
