package review

import (
	"github.com/spf13/cobra"
)

func create(client *github.GitHubClient, format, file string) error {
	return nil
}

func newCreateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "review create",
		Short: "review create",
		Long: `
Examples:
  githubreview review create --pr https://github.com/owner/repo/pull/42 --format simple --file review.json`,
		Example: `create`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			format, err := cmd.Flags().GetString("format")
			if err != nil {
				return err
			}
			file, err := cmd.Flags().GetString("file")
			if err != nil {
				return err
			}
			client := util.newGitHubClient()

			return create(client, format, file)
		},
	}

	cmd.Flags().String("format", "simple", "format")
	cmd.Flags().String("file", "", "file to write output to (default: stdout)")
	_ = cmd.MarkFlagRequired("file")

	return cmd
}
