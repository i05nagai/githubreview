package review

import (
	"github.com/spf13/cobra"
)

func newCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "review create <pr-url>",
		Short: "review",
		Long:  `review `,
	}

	cmd.AddCommand(newCreateCommand())

	return cmd
}
