package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/api"
)

func prepaymentCommand() *cobra.Command {
	var company, account, pdf string
	var path, from, to string
	var jsonOutput bool
	command := &cobra.Command{
		Use:     "prepayment (--company CODE --from DATE --to DATE | --file PATH)",
		Short:   "Read a prepayment statement from e-MTA or a local CSV or HTML file",
		Long:    "Online mode requires a company and an inclusive date range. Select the account type shown by balance. Use --pdf to save the portal statement. Local mode reads a UTF-8 export offline with optional date filters.",
		Example: "  emta prepayment --company 12345678 --from 2026-01-01 --to 2026-12-31 --account E --pdf year.pdf\n  emta prepayment --file account.csv --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var statement *api.PrepaymentStatement
			var err error
			if cmd.Flags().Changed("file") {
				body, e := readExport(path)
				if e != nil {
					return e
				}
				statement, err = api.ParsePrepayment(body, from, to)
			} else {
				if company == "" || from == "" || to == "" {
					return errors.New("online statements require --company, --from and --to")
				}
				c, e := accountingClient(company)
				if e != nil {
					return e
				}
				if cmd.Flags().Changed("pdf") {
					if pdf == "" {
						return errors.New("--pdf requires a new file path")
					}
					b, e := c.StatementPDF(company, account, from, to)
					if e != nil {
						return e
					}
					return saveStatement(pdf, b)
				}
				statement, err = c.Statement(company, account, from, to)
			}
			if err != nil {
				return err
			}
			if jsonOutput {
				encoder := json.NewEncoder(cmd.OutOrStdout())
				encoder.SetIndent("", "  ")
				return encoder.Encode(statement)
			}
			if statement.Company != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Company %s | Account %s | %s to %s | %d transactions\n", statement.Company, api.CleanCell(statement.Account), statement.From, statement.To, len(statement.Transactions))
			}
			writer := table.NewWriter()
			writer.SetOutputMirror(cmd.OutOrStdout())
			writer.SetStyle(table.StyleLight)
			header := table.Row{"Date", "Kind", "Amount (EUR)", "Inflow (EUR)", "Settlement (EUR)"}
			for _, column := range statement.Columns {
				header = append(header, api.CleanCell(column))
			}
			writer.AppendHeader(header)
			for _, tx := range statement.Transactions {
				row := table.Row{tx.Date, tx.Kind, tx.Amount, tx.Inflow, tx.Settlement}
				for _, cell := range tx.Cells {
					row = append(row, api.CleanCell(cell))
				}
				writer.AppendRow(row)
			}
			writer.Render()
			return nil
		},
	}
	command.Flags().StringVar(&path, "file", "", "Local UTF-8 CSV or HTML export (offline)")
	command.Flags().StringVar(&from, "from", "", "First transaction date, YYYY-MM-DD (inclusive)")
	command.Flags().StringVar(&to, "to", "", "Last transaction date, YYYY-MM-DD (inclusive)")
	command.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON with normalized amounts and transaction cells")
	command.Flags().StringVar(&company, "company", "", "Represented company's eight-digit registry code")
	command.Flags().StringVar(&account, "account", "E", "Prepayment account type from balance")
	command.Flags().StringVar(&pdf, "pdf", "", "Save the portal PDF to a new private file")
	command.MarkFlagsOneRequired("company", "file")
	command.MarkFlagsMutuallyExclusive("company", "file")
	command.MarkFlagsMutuallyExclusive("file", "account")
	command.MarkFlagsMutuallyExclusive("file", "pdf")
	command.MarkFlagsMutuallyExclusive("json", "pdf")
	return command
}
func init() { rootCmd.AddCommand(prepaymentCommand()) }

func saveStatement(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("cannot create statement PDF. Choose a new writable path")
	}
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(path)
		return errors.New("cannot save statement PDF")
	}
	return nil
}
