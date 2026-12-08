package githubx

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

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
