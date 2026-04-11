package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"githubreview/internal/checkstyle"
	"githubreview/internal/github"
	"githubreview/internal/review"
)

type config struct {
	Token       string
	StripPrefix string
	DryRun      bool
}

var cfg config

var rootCmd = &cobra.Command{
	Use:   "githubreview <checkstyle-file> <pr-url>",
	Short: "Post checkstyle violations as GitHub PR review comments",
	Long: `githubreview reads a checkstyle XML report and posts each violation
as an inline review comment on the specified GitHub pull request.

Violations on lines not present in the PR diff are summarised in the
review body instead of as inline comments.

Examples:
  githubreview checkstyle-result.xml https://github.com/owner/repo/pull/42
  githubreview --strip-prefix /home/runner/work/repo/ report.xml https://github.com/owner/repo/pull/42
  githubreview --dry-run report.xml https://github.com/owner/repo/pull/42`,
	Args:         cobra.ExactArgs(2),
	RunE:         run,
	SilenceUsage: true, // don't print usage on runtime errors
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVar(&cfg.Token, "token", "", "GitHub personal access token (falls back to GITHUB_TOKEN env var)")
	rootCmd.Flags().StringVar(&cfg.StripPrefix, "strip-prefix", "", "path prefix to strip from checkstyle file paths before matching")
	rootCmd.Flags().BoolVar(&cfg.DryRun, "dry-run", false, "print the review JSON instead of posting it to GitHub")
}

func run(_ *cobra.Command, args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	checkstyleFile := args[0]
	prURL := args[1]

	// Resolve GitHub token.
	token := cfg.Token
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	if token == "" && !cfg.DryRun {
		return errors.New("a GitHub token is required: use --token or set the GITHUB_TOKEN environment variable")
	}

	// Parse the PR URL.
	owner, repo, prNumber, err := parsePRURL(prURL)
	if err != nil {
		return fmt.Errorf("invalid PR URL: %w", err)
	}

	// Validate that the checkstyle path is a regular file before opening.
	fi, err := os.Stat(checkstyleFile)
	if err != nil {
		return fmt.Errorf("stat checkstyle file: %w", err)
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("checkstyle file must be a regular file: %s", checkstyleFile)
	}

	f, err := os.Open(checkstyleFile)
	if err != nil {
		return fmt.Errorf("open checkstyle file: %w", err)
	}
	defer f.Close()

	violations, err := checkstyle.Parse(f)
	if err != nil {
		return fmt.Errorf("parse checkstyle file: %w", err)
	}
	if len(violations) == 0 {
		fmt.Println("No violations found in checkstyle report — nothing to post.")
		return nil
	}
	fmt.Printf("Found %d violation(s) in checkstyle report.\n", len(violations))

	// Fetch PR metadata and changed files concurrently.
	gh := github.NewClient(token)

	type prFetch struct {
		pr  *github.PR
		err error
	}
	type filesFetch struct {
		files []github.PRFile
		err   error
	}

	prCh := make(chan prFetch, 1)
	filesCh := make(chan filesFetch, 1)
	go func() { pr, err := gh.GetPR(ctx, owner, repo, prNumber); prCh <- prFetch{pr, err} }()
	go func() {
		files, err := gh.GetPRFiles(ctx, owner, repo, prNumber)
		filesCh <- filesFetch{files, err}
	}()

	prFetched := <-prCh
	filesFetched := <-filesCh
	if prFetched.err != nil {
		return fmt.Errorf("fetch PR: %w", prFetched.err)
	}
	if filesFetched.err != nil {
		return fmt.Errorf("fetch PR files: %w", filesFetched.err)
	}
	pr := prFetched.pr
	prFiles := filesFetched.files

	fmt.Printf("PR has %d changed file(s).\n", len(prFiles))

	// Match violations to diff lines.
	result := review.Match(review.Config{
		StripPrefix: cfg.StripPrefix,
		Violations:  violations,
		PRFiles:     prFiles,
	})

	fmt.Printf("%d inline comment(s), %d violation(s) not in diff.\n",
		len(result.Comments), len(result.Skipped))

	body := review.BuildSkippedBody(result.Skipped)

	if len(result.Comments) == 0 && body == "" {
		fmt.Println("No violations matched the PR diff — nothing to post.")
		return nil
	}

	reviewReq := &github.CreateReviewRequest{
		CommitID: pr.Head.SHA,
		Body:     body,
		Event:    "COMMENT",
		Comments: result.Comments,
	}

	if cfg.DryRun {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		fmt.Println("--- dry-run: review request JSON ---")
		return enc.Encode(reviewReq)
	}

	resp, err := gh.CreateReview(ctx, owner, repo, prNumber, reviewReq)
	if err != nil {
		return fmt.Errorf("create review: %w", err)
	}
	fmt.Printf("Review posted: %s\n", resp.HTMLURL)
	return nil
}

// parsePRURL extracts owner, repo, and PR number from a GitHub PR URL.
// Accepts: https://github.com/{owner}/{repo}/pull/{number}[/...]
func parsePRURL(rawURL string) (owner, repo string, number int, err error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", 0, err
	}
	if u.Host != "github.com" {
		return "", "", 0, fmt.Errorf("not a github.com URL: %s", u.Host)
	}

	// Path: /{owner}/{repo}/pull/{number}[/...]
	parts := strings.SplitN(strings.TrimPrefix(u.Path, "/"), "/", 5)
	if len(parts) < 4 || parts[2] != "pull" {
		return "", "", 0, fmt.Errorf("expected path /{owner}/{repo}/pull/{number}, got %s", u.Path)
	}

	number, err = strconv.Atoi(parts[3])
	if err != nil {
		return "", "", 0, fmt.Errorf("PR number %q is not an integer", parts[3])
	}
	return parts[0], parts[1], number, nil
}
