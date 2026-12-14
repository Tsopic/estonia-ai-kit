package cmd

import (
	"strings"
	"testing"
)

func TestDraftWritesRequireNoPayoutConfirmation(t *testing.T) {
	saved := expectedCompany
	defer func() { expectedCompany = saved }()
	expectedCompany = "12345678"
	for _, flag := range []string{"--create-draft", "--update-draft", "--check-draft"} {
		c := correctionCommand()
		c.SilenceErrors, c.SilenceUsage = true, true
		c.SetArgs([]string{"51", "--period", "2026-02", "--amount", "1234.56", flag})
		if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "no payout or offset") {
			t.Errorf("missing confirmation guard for %s: %v", flag, err)
		}
	}
}
