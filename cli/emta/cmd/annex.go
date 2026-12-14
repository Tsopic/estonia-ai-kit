package cmd

import (
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/api"
)

func readExport(path string) ([]byte, error) {
	const maxExport = 32 << 20
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("cannot open export")
	}
	defer file.Close()
	body, err := io.ReadAll(io.LimitReader(file, maxExport+1))
	if err != nil || len(body) > maxExport {
		return nil, errors.New("cannot read export or it exceeds 32 MiB")
	}
	return body, nil
}

func annexCommand(kind, label string) *cobra.Command {
	var path string
	var jsonOutput bool
	command := &cobra.Command{
		Use: kind + " [declaration-id]", Short: "Read " + label + " from a declaration view or local CSV/HTML table",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (len(args) == 1) == (path != "") {
				return errors.New("supply exactly one declaration ID or --file PATH")
			}
			var rows [][]string
			var err error
			if path != "" {
				if expectedCompany != "" {
					return errors.New("--company checks online pages only. Verify local exports separately")
				}
				data, e := readExport(path)
				if e != nil {
					return e
				}
				rows, err = api.ParseAnnex(data, kind)
			} else {
				session, e := loadSession()
				if e != nil {
					return e
				}
				rows, err = api.NewClient(session).GetAnnex(args[0], kind)
			}
			if err != nil {
				return err
			}
			if jsonOutput {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]any{"form": kind, "columns": rows[0], "rows": rows[1:]})
			}
			t := table.NewWriter()
			t.SetStyle(table.StyleLight)
			t.SetOutputMirror(cmd.OutOrStdout())
			for i, rec := range rows {
				row := table.Row{}
				for _, v := range rec {
					row = append(row, api.CleanCell(v))
				}
				if i == 0 {
					t.AppendHeader(row)
				} else {
					t.AppendRow(row)
				}
			}
			t.Render()
			return nil
		},
	}
	command.Flags().StringVar(&path, "file", "", "Read a local UTF-8 CSV or HTML table without signing in")
	command.Flags().BoolVar(&jsonOutput, "json", false, "Print column labels and rows as JSON")
	return command
}
