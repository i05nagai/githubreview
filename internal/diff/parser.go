package diff

import (
	"bufio"
	"strconv"
	"strings"
)

// ValidLines returns the set of new-file line numbers that can receive a PR
// review comment for the given patch string (as returned by the GitHub API).
//
// Only lines present in the new file (context lines and additions) are included.
// Deleted lines and binary files (empty patch) yield an empty set.
func ValidLines(patch string) map[int]bool {
	valid := make(map[int]bool)
	if patch == "" {
		return valid
	}

	currentLine := 0
	scanner := bufio.NewScanner(strings.NewReader(patch))
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "@@"):
			// Hunk header: @@ -old_start[,count] +new_start[,count] @@ [context]
			currentLine = parseHunkStart(line) - 1
		case strings.HasPrefix(line, `\`):
			// "\ No newline at end of file" — skip, does not advance either counter.
		case strings.HasPrefix(line, "-"):
			// Deletion — exists in old file only; does not advance new-file counter.
		default:
			// Addition ("+") or context (" ") line — exists in new file.
			currentLine++
			valid[currentLine] = true
		}
	}
	return valid
}

// parseHunkStart extracts the new-file start line from a hunk header line.
// Example input: "@@ -3,7 +10,8 @@ func foo() {"
// Returns 10.
func parseHunkStart(header string) int {
	i := strings.Index(header, "+")
	if i < 0 {
		return 1
	}
	i++ // skip the "+"
	j := i
	for j < len(header) && header[j] >= '0' && header[j] <= '9' {
		j++
	}
	n, err := strconv.Atoi(header[i:j])
	if err != nil || n == 0 {
		return 1
	}
	return n
}
