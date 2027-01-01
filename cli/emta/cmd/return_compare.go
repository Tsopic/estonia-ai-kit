package cmd

import (
	"encoding/json"

	"github.com/spf13/cobra"
	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/api"
)

func compareReturnCommand(kmd bool) *cobra.Command {
	var source, export, period string
	name, help, format, compare := "compare-contribution", "Compare a single equity contribution with e-MTA's annex 7 export offline", "TSD XML", api.CompareContribution
	if kmd {
		name, help, format, compare = "compare", "Compare a simple KMD6 main form with e-MTA's English CSV export offline", "KMD main form ZIP or CSV", api.CompareKMD
	}
	command := &cobra.Command{Use: name, Short: help, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		company, _ := cmd.Flags().GetString("company")
		original, e := readExport(source)
		if e != nil {
			return e
		}
		downloaded, e := readExport(export)
		if e != nil {
			return e
		}
		result, e := compare(original, downloaded, company, period)
		if e != nil {
			return e
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
	}}
	command.Flags().StringVar(&source, "file", "", "Original XML")
	command.Flags().StringVar(&export, "export", "", "Downloaded "+format)
	command.Flags().StringVar(&period, "period", "", "Expected period YYYY-MM")
	for _, s := range []string{"file", "export", "period"} {
		_ = command.MarkFlagRequired(s)
	}
	return command
}

func init() {
	kmd := &cobra.Command{Use: "kmd", Short: "VAT return (KMD) checks"}
	kmd.PersistentFlags().String("company", "", "Expected eight-digit registry code")
	kmd.AddCommand(compareReturnCommand(true))
	rootCmd.AddCommand(kmd)
}
