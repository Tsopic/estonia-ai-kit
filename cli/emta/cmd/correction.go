package cmd

import (
	"encoding/json"
	"errors"

	"github.com/spf13/cobra"
	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/api"
)

func correctionCommand() *cobra.Command {
	var period, amount, draft string
	var create, noPayout, apply, check bool
	cmd := &cobra.Command{
		Use:   "prepare-dividend-correction declaration-id",
		Short: "Preview removal of a single unpaid DK dividend from a filed Estonian TSD",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if expectedCompany == "" || period == "" || amount == "" {
				return errors.New("specify --company, --period and --amount")
			}
			if (create || apply || check) && !noPayout {
				return errors.New("creating a correction requires confirmation of no payout or offset")
			}
			s, err := loadSession()
			if err != nil {
				return err
			}
			result, err := api.NewClient(s).PrepareDividendCorrection(args[0], period, amount, draft, create, apply, check)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(result)
		},
	}
	cmd.Flags().StringVar(&period, "period", "", "Payment month YYYY-MM")
	cmd.Flags().StringVar(&amount, "amount", "", "Expected full unpaid DK amount in EUR, e.g. 100.00")
	cmd.Flags().StringVar(&draft, "draft-id", "", "Check the specified existing copy instead of opening a new one")
	cmd.Flags().BoolVar(&check, "check-draft", false, "Refresh and validate a previously updated unsubmitted copy in e-MTA")
	cmd.Flags().BoolVar(&apply, "update-draft", false, "Apply the previewed removal to the specified unsubmitted copy only")
	cmd.Flags().BoolVar(&create, "create-draft", false, "Create an unsubmitted copy in e-MTA")
	cmd.Flags().BoolVar(&noPayout, "confirm-no-payout", false, "The owner confirmed no payment in cash or kind and no offset")
	return cmd
}
