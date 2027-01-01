package cmd

import (
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/api"
)

func newINF14Command() *cobra.Command {
	var company, year, file, draft string
	root := &cobra.Command{Use: "inf14", Short: "Annual INF 14 part III health expenses (XML)"}
	flags := root.PersistentFlags()
	flags.StringVar(&company, "company", "", "Expected eight-digit registry code")
	flags.StringVar(&year, "year", "", "Expected calendar year (YYYY)")
	flags.StringVar(&file, "file", "", "Reviewed annual part III XML")
	for _, key := range []string{"company", "year", "file"} {
		_ = root.MarkPersistentFlagRequired(key)
	}
	for _, item := range []struct{ name, desc string }{
		{"check", "Validate and print the local XML without contacting e-MTA"},
		{"status", "Check the portal status and compare the exported XML"},
		{"submit", "Confirm the exact reviewed draft and verify the resulting filing"},
		{"import", "Upload XML only if the year is empty. This creates a draft"},
	} {
		sub := &cobra.Command{Use: item.name, Short: item.desc, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
			f, e := os.Open(file)
			if e != nil {
				return errors.New("cannot open INF14 XML")
			}
			defer f.Close()
			xml, e := io.ReadAll(io.LimitReader(f, 65537))
			if e != nil {
				return errors.New("cannot read INF14 XML")
			}
			form, e := api.ParseINF14(xml, company, year)
			if e != nil {
				return e
			}
			if cmd.Name() == "check" {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(form)
			}
			s, e := loadSession()
			if e != nil {
				return e
			}
			if s.CompanyCode != company {
				return errors.New("different saved company. Run emta login for the requested company")
			}
			client := api.NewClient(s)
			var result api.INF14Status
			switch cmd.Name() {
			case "status":
				result, e = client.CheckINF14(xml, company, year)
			case "import":
				result, e = client.ImportINF14(xml, company, year)
			case "submit":
				result, e = client.SubmitINF14(xml, company, year, draft)
			default:
				return errors.New("unknown INF14 operation")
			}
			if e != nil {
				return e
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
		}}
		if item.name == "submit" {
			sub.Flags().StringVar(&draft, "draft-id", "", "ID of the reviewed draft to confirm")
			_ = sub.MarkFlagRequired("draft-id")
		}
		root.AddCommand(sub)
	}
	return root
}
func init() { rootCmd.AddCommand(newINF14Command()) }
