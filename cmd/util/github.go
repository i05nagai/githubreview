package util

import (
	"os"

	"github.com/i05nagai/githubreview/internal/github"
)

func newGitHubClient() *github.Client {
	token, found := os.LookupEnv("GITHUB_TOKEN")
	if !found {
		// Handle the case where the token is not found
		panic("GITHUB_TOKEN environment variable is not set")
	}
	client := github.NewClient(token)
	return client
}
