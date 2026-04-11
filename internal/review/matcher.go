package review

import (
	"fmt"
	"strings"

	"githubreview/internal/checkstyle"
	"githubreview/internal/diff"
	"githubreview/internal/github"
)

// Config carries everything the matcher needs to build a review.
type Config struct {
	StripPrefix string
	Violations  []checkstyle.Violation
	PRFiles     []github.PRFile
}

// Result holds comments that can be posted and violations that were skipped.
type Result struct {
	Comments []github.ReviewComment
	Skipped  []checkstyle.Violation
}

// Match cross-references checkstyle violations against the PR diff and returns
// inline comments for lines that appear in the diff and skipped violations for
// all others.
func Match(cfg Config) Result {
	// Build per-file valid-line sets from the diff patches.
	validLines := make(map[string]map[int]bool, len(cfg.PRFiles))
	for _, f := range cfg.PRFiles {
		validLines[f.Filename] = diff.ValidLines(f.Patch)
	}

	// Build an index: normalized checkstyle path → PR filename.
	// We use suffix matching: if the PR filename is a suffix of the normalized
	// checkstyle path, we consider it a match.
	prFilenames := make([]string, len(cfg.PRFiles))
	for i, f := range cfg.PRFiles {
		prFilenames[i] = f.Filename
	}

	var result Result
	for _, v := range cfg.Violations {
		normalized := normalizePath(v.File, cfg.StripPrefix)
		prFile, ok := matchFile(normalized, prFilenames)
		if !ok {
			result.Skipped = append(result.Skipped, v)
			continue
		}

		if !validLines[prFile][v.Line] {
			result.Skipped = append(result.Skipped, v)
			continue
		}

		result.Comments = append(result.Comments, github.ReviewComment{
			Path: prFile,
			Line: v.Line,
			Side: "RIGHT",
			Body: formatComment(v),
		})
	}
	return result
}

// BuildSkippedBody formats skipped violations as a markdown table for the
// top-level review body. Returns an empty string if there are no skipped items.
func BuildSkippedBody(skipped []checkstyle.Violation) string {
	if len(skipped) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("## Checkstyle violations not in diff\n\n")
	sb.WriteString("The following violations could not be posted as inline comments ")
	sb.WriteString("because their lines are not part of this PR's diff.\n\n")
	sb.WriteString("| File | Line | Severity | Message |\n")
	sb.WriteString("|------|------|----------|---------|\n")
	for _, v := range skipped {
		fmt.Fprintf(&sb, "| `%s` | %d | %s | %s |\n",
			v.File, v.Line, v.Severity, escapeMarkdown(v.Message))
	}
	return sb.String()
}

// normalizePath strips the configured prefix and any leading slash from a
// checkstyle file path, producing a path relative to the repo root.
func normalizePath(filePath, stripPrefix string) string {
	p := filePath
	if stripPrefix != "" {
		p = strings.TrimPrefix(p, stripPrefix)
	}
	return strings.TrimPrefix(p, "/")
}

// matchFile finds the PR filename that best matches a normalized checkstyle path.
// It first tries an exact match, then checks if any PR filename is a suffix of
// the checkstyle path (to handle cases where the strip-prefix is incomplete).
func matchFile(normalizedPath string, prFilenames []string) (string, bool) {
	// Exact match first.
	for _, name := range prFilenames {
		if name == normalizedPath {
			return name, true
		}
	}
	// Suffix match: PR path must be a suffix of normalized checkstyle path,
	// preceded by "/" (or being the full path).
	for _, name := range prFilenames {
		if strings.HasSuffix(normalizedPath, "/"+name) {
			return name, true
		}
	}
	return "", false
}

// formatComment builds the markdown body for a single inline review comment.
func formatComment(v checkstyle.Violation) string {
	icon := severityIcon(v.Severity)
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s **%s**: %s", icon, v.Severity, v.Message)
	if v.Source != "" {
		fmt.Fprintf(&sb, "\n\n*Source: `%s`*", v.Source)
	}
	if v.Column > 0 {
		fmt.Fprintf(&sb, "\n\n*Column: %d*", v.Column)
	}
	return sb.String()
}

func severityIcon(severity string) string {
	switch strings.ToLower(severity) {
	case "error":
		return ":red_circle:"
	case "warning":
		return ":yellow_circle:"
	case "info":
		return ":blue_circle:"
	default:
		return ":white_circle:"
	}
}

func escapeMarkdown(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
