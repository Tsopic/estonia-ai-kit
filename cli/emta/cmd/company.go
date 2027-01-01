package cmd

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/api"
)

const switchHint = "different saved company. Run 'emta company use --company CODE' first"

func newCompanyCommand() *cobra.Command {
	root := &cobra.Command{Use: "company", Short: "List or switch represented companies within the current Smart-ID session"}
	var code string
	var asJSON bool
	root.PersistentFlags().BoolVar(&asJSON, "json", false, "Print JSON")
	list := &cobra.Command{Use: "list", Short: "List represented Estonian companies", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		s, err := loadSession()
		if err != nil {
			return err
		}
		rows, err := api.NewClient(s).Companies()
		if err != nil {
			return err
		}
		if asJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(rows)
		}
		for _, row := range rows {
			fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", row.Code, row.Name)
		}
		return nil
	}}
	use := &cobra.Command{Use: "use --company CODE", Short: "Select and verify the represented company in e-MTA and save it in the keychain", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		s, err := loadSession()
		if err != nil {
			return err
		}
		row, err := api.NewClient(s).SelectCompany(code)
		if err != nil {
			return err
		}
		if err := saveSession(s); err != nil {
			return errors.New("company selected in e-MTA but keychain update failed. Select the company again before continuing")
		}
		if asJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(row)
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Selected: %s (%s)\n", row.Name, row.Code)
		return err
	}}
	use.Flags().StringVar(&code, "company", "", "Eight-digit Estonian registry code")
	_ = use.MarkFlagRequired("company")
	root.AddCommand(list, use)
	return root
}
func init() { rootCmd.AddCommand(newCompanyCommand()) }
