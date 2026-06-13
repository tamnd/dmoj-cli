package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search DMOJ problems by name or code",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			n := a.effectiveLimit(20)
			a.progressf("searching problems for %q...", query)
			results, err := a.client.Search(cmd.Context(), query, n)
			if err != nil {
				return httpErr(err)
			}
			return a.renderOrEmpty(results, len(results))
		},
	}
}
