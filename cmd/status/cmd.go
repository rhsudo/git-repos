package status

import (
	"github.com/roberthamel/git-repos/cmd"
	"github.com/spf13/cobra"
)

// NewCmd creates a new cobra command for the status subcommand
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "status",
		Short:         "Check repository synchronization status",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runStatus(cmd)
		},
	}
	cmd.Flags().BoolVarP(&porcelain, "porcelain", "p", false, "Output machine-parseable status")
	return cmd
}

func init() {
	cmd.RootCmd().AddCommand(NewCmd())
}