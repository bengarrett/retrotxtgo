//nolint:exhaustruct_v5
package cmd

import (
	"fmt"
	"strings"

	"github.com/bengarrett/retrotxtgo/cmd/example"
	"github.com/bengarrett/retrotxtgo/cmd/internal/flag"
	"github.com/bengarrett/retrotxtgo/cmd/list"
	"github.com/spf13/cobra"
)

func Table() *cobra.Command {
	s := "Display one or more code page tables"
	l := "Display one or more code page tables."
	expl := strings.Builder{}
	example.Table.String(&expl)
	c := &cobra.Command{
		Use:     "table [code page names or aliases]",
		Aliases: []string{"t"},
		Short:   s,
		Long:    l,
		Example: expl.String(),
		GroupID: IDcodepage,
		RunE: func(cmd *cobra.Command, args []string) error {
			if all, _ := cmd.Flags().GetBool("all"); all {
				return list.Tables(cmd.OutOrStdout())
			}
			if err := flag.Help(cmd, args...); err != nil {
				return fmt.Errorf("command table: %w", err)
			}
			return list.Table(cmd.OutOrStdout(), args...)
		},
	}
	c.Flags().BoolP("all", "a", false, "display all code page character tables")
	return c
}

func Tables() *cobra.Command {
	return &cobra.Command{
		Use:     "tables",
		Short:   "Display all code page character tables",
		Long:    "Display all code page character tables.",
		Hidden:  true,
		GroupID: IDcodepage,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return list.Tables(cmd.OutOrStdout())
		},
	}
}

func init() {
	Cmd.AddCommand(Table())
	Cmd.AddCommand(Tables())
}
