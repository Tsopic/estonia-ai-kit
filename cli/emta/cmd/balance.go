package cmd

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/api"
)

func accountingClient(company string) (*api.Client, error) {
	session, err := loadSession()
	if err != nil {
		return nil, err
	}
	if session.CompanyCode != company || company == "" {
		return nil, fmt.Errorf("use emta login --company for the requested company")
	}
	return api.NewClient(session), nil
}

func reportTable(out io.Writer, header table.Row) table.Writer {
	t := table.NewWriter()
	t.SetOutputMirror(out)
	t.SetStyle(table.StyleLight)
	t.AppendHeader(header)
	return t
}

func balanceCommand() *cobra.Command {
	var company, date, basis string
	var asJSON bool
	cmd := &cobra.Command{
		Use:     "balance --company CODE --as-of YYYY-MM-DD",
		Short:   "Read dated prepayment balances and claims from e-MTA",
		Long:    "Run the portal balance query for a represented company. Accrual includes separate interest. The MTA closure view omits it. This report is not a signed certificate.",
		Example: "  emta balance --company 12345678 --as-of 2026-12-31 --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := accountingClient(company)
			if err != nil {
				return err
			}
			report, err := c.Balance(company, date, basis)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if asJSON {
				return json.NewEncoder(out).Encode(report)
			}
			fmt.Fprintf(out, "Company %s | %s | %s\n", company, date, basis)
			t := reportTable(out, table.Row{"Prepayment account", "Balance (EUR)"})
			for _, a := range report.Accounts {
				t.AppendRow(table.Row{api.CleanCell(a.Type), a.Balance})
			}
			t.Render()
			t = reportTable(out, table.Row{"Claim", "Period", "Document type", "Document number", "EUR"})
			for _, r := range report.Claims {
				t.AppendRow(table.Row{api.CleanCell(r.ClaimTypeCode), api.CleanCell(r.TaxPeriodCode), api.CleanCell(r.DocumentTypeCode), api.CleanCell(r.DocumentNr), r.Balance})
			}
			t.AppendFooter(table.Row{"Total claims", "", "", "", report.ClaimsTotal})
			t.Render()
			if report.Interest != "" {
				fmt.Fprintf(out, "Interest (EUR) %s\n", report.Interest)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&company, "company", "", "Represented company's eight-digit registry code")
	cmd.Flags().StringVar(&date, "as-of", "", "Date of the balance query (YYYY-MM-DD)")
	cmd.Flags().StringVar(&basis, "basis", "accrual", "Portal query basis (accrual or mta)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON with exact EUR decimal strings")
	_ = cmd.MarkFlagRequired("company")
	_ = cmd.MarkFlagRequired("as-of")
	return cmd
}

func claimsCommand() *cobra.Command {
	var company string
	var asJSON bool
	cmd := &cobra.Command{
		Use:     "claims --company CODE",
		Short:   "Read current claims and interest from the e-MTA dashboard",
		Long:    "Read the current dashboard for the represented company. Categories may overlap. Use balance --as-of for a historical date.",
		Example: "  emta claims --company 12345678 --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := accountingClient(company)
			if err != nil {
				return err
			}
			r, err := c.CurrentClaims(company)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if asJSON {
				return json.NewEncoder(out).Encode(r)
			}
			fmt.Fprintf(out, "Company %s | Current | %s UTC\n", company, r.RetrievedAt.Format("2006-01-02 15:04:05"))
			t := reportTable(out, table.Row{"Dashboard", "EUR"})
			g := r.Groups
			t.AppendRows([]table.Row{
				{"Due", g.Due},
				{"Future", g.Future},
				{"Scheduled", g.Scheduled},
				{"Contested", g.Contested},
				{"Bailiff", g.Bailiff},
				{"State fees and securities", g.StateFees},
				{"Notional interest", r.Interest.Notional},
				{"Scheduled interest", r.Interest.Scheduled},
				{"Total interest", r.Interest.Total},
				{"Portal total", r.Total},
			})
			t.Render()
			return nil
		},
	}
	cmd.Flags().StringVar(&company, "company", "", "Represented company's eight-digit registry code")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON with exact EUR decimal strings")
	_ = cmd.MarkFlagRequired("company")
	return cmd
}

func init() { rootCmd.AddCommand(balanceCommand(), claimsCommand()) }
