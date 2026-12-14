package cmd

import (
	"encoding/json"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/api"
)

func init() {
	var path, from, to string
	var jsonOutput bool
	command := &cobra.Command{
		Use:   "prepayment --file PATH",
		Short: "Read prepayment account transactions from a local CSV or HTML export",
		Long:  "Read a UTF-8 e-MTA prepayment account export locally. No login or network requests. Dates are filtered inclusively; amounts are exact EUR decimal strings. Unsupported columns remain available in the original columns and cells.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := readExport(path)
			if err != nil {
				return err
			}
			statement, err := api.ParsePrepayment(body, from, to)
			if err != nil {
				return err
			}
			if jsonOutput {
				encoder := json.NewEncoder(cmd.OutOrStdout())
				encoder.SetIndent("", "  ")
				return encoder.Encode(statement)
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
	command.Flags().StringVar(&path, "file", "", "Local UTF-8 CSV or HTML export (required)")
	command.Flags().StringVar(&from, "from", "", "First transaction date, YYYY-MM-DD (inclusive)")
	command.Flags().StringVar(&to, "to", "", "Last transaction date, YYYY-MM-DD (inclusive)")
	command.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON with original columns and cells")
	if err := command.MarkFlagRequired("file"); err != nil {
		panic(err)
	}
	rootCmd.AddCommand(command)
}
