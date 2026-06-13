package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) contestsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "contests",
		Short: "List DMOJ contests",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching %d contests...", n)
			contests, err := a.client.Contests(cmd.Context(), n)
			if err != nil {
				return httpErr(err)
			}
			return a.renderOrEmpty(contests, len(contests))
		},
	}
}
