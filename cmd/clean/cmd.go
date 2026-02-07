package clean

import (
	"github.com/roberthamel/git-repos/cmd"
	"github.com/spf13/cobra"
)

// NewCmd creates a new cobra command for the clean subcommand
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "clean",
		Short:         "Delete all local directories managed by .gitrepos",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runClean(cmd)
		},
	}
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "Show what would be deleted without deleting")
	return cmd
}

func init() {
	cmd.RootCmd().AddCommand(NewCmd())
}
