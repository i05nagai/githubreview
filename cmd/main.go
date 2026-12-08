package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

type config struct {
	Token  string
	DryRun bool
}

func run(cmd *cobra.Command, args []string) error {
	return nil
}

func main() {
	rootCmd := &cobra.Command{
		Use:          "cli",
		Short:        "Post checkstyle violations as GitHub PR review comments",
		Long:         `cli`,
		Args:         cobra.ExactArgs(2),
		RunE:         run,
		SilenceUsage: true, // don't print usage on runtime errors
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
