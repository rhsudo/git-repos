package apply

import (
	"github.com/roberthamel/git-repos/cmd"
	"github.com/spf13/cobra"
)

// NewCmd creates a new cobra command for the apply subcommand
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "apply",
		Short:         "Apply repository updates to match configured versions",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runApply(cmd)
		},
	}
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "Show what would be done without making changes")
	return cmd
}

func init() {
	cmd.RootCmd().AddCommand(NewCmd())
}