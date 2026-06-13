package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) usersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "users",
		Short: "List DMOJ users by points",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching %d users...", n)
			users, err := a.client.Users(cmd.Context(), n)
			if err != nil {
				return httpErr(err)
			}
			return a.renderOrEmpty(users, len(users))
		},
	}
}
