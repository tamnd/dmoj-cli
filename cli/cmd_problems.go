package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) problemsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "problems",
		Short: "List DMOJ problems ordered by descending points",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching %d problems...", n)
			problems, err := a.client.Problems(cmd.Context(), n)
			if err != nil {
				return httpErr(err)
			}
			return a.renderOrEmpty(problems, len(problems))
		},
	}
}
