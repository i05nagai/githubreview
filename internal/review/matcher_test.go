package review

import (
	"strings"
	"testing"

	"githubreview/internal/checkstyle"
	"githubreview/internal/github"
)

func TestMatch(t *testing.T) {
	prFiles := []github.PRFile{
		{
			Filename: "src/main.go",
			Patch: `@@ -0,0 +1,5 @@
+package main
+
+import "fmt"
+
+func main() {`,
		},
		{
			Filename: "src/util.go",
			Patch: `@@ -10,4 +10,5 @@
 context
+new line
 context2
-old line
 context3`,
		},
	}

	violations := []checkstyle.Violation{
		// Exact path match, line in diff → should produce inline comment.
		{File: "src/main.go", Line: 1, Severity: "error", Message: "bad package", Source: "pkg.Check"},
		// Absolute path with strip prefix → should match after stripping.
		{File: "/home/ci/repo/src/util.go", Line: 11, Severity: "warning", Message: "line too long", Source: "line.Check"},
		// Line not in diff → should be skipped.
		{File: "src/main.go", Line: 99, Severity: "error", Message: "not in diff"},
		// File not in PR → should be skipped.
		{File: "src/other.go", Line: 1, Severity: "error", Message: "not in PR"},
	}

	result := Match(Config{
		StripPrefix: "/home/ci/repo/",
		Violations:  violations,
		PRFiles:     prFiles,
	})

	if len(result.Comments) != 2 {
		t.Errorf("expected 2 comments, got %d: %+v", len(result.Comments), result.Comments)
	}
	if len(result.Skipped) != 2 {
		t.Errorf("expected 2 skipped, got %d: %+v", len(result.Skipped), result.Skipped)
	}

	// Verify comment fields.
	c0 := result.Comments[0]
	if c0.Path != "src/main.go" || c0.Line != 1 || c0.Side != "RIGHT" {
		t.Errorf("comment[0] unexpected: %+v", c0)
	}
	if !strings.Contains(c0.Body, "bad package") {
		t.Errorf("comment[0] body missing message: %s", c0.Body)
	}

	c1 := result.Comments[1]
	if c1.Path != "src/util.go" || c1.Line != 11 {
		t.Errorf("comment[1] unexpected: %+v", c1)
	}
}

func TestNormalizePath(t *testing.T) {
	tests := []struct {
		path        string
		stripPrefix string
		want        string
	}{
		{"/home/ci/repo/src/main.go", "/home/ci/repo/", "src/main.go"},
		{"src/main.go", "", "src/main.go"},
		{"/src/main.go", "", "src/main.go"},
		{"/home/ci/repo/src/main.go", "", "home/ci/repo/src/main.go"},
	}

	for _, tt := range tests {
		got := normalizePath(tt.path, tt.stripPrefix)
		if got != tt.want {
			t.Errorf("normalizePath(%q, %q) = %q, want %q", tt.path, tt.stripPrefix, got, tt.want)
		}
	}
}

func TestBuildSkippedBody(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		body := BuildSkippedBody(nil)
		if body != "" {
			t.Errorf("expected empty string for no skipped violations, got %q", body)
		}
	})

	t.Run("with violations", func(t *testing.T) {
		skipped := []checkstyle.Violation{
			{File: "src/main.go", Line: 99, Severity: "error", Message: "some error"},
		}
		body := BuildSkippedBody(skipped)
		if !strings.Contains(body, "src/main.go") {
			t.Errorf("body missing file name: %s", body)
		}
		if !strings.Contains(body, "99") {
			t.Errorf("body missing line number: %s", body)
		}
		if !strings.Contains(body, "some error") {
			t.Errorf("body missing message: %s", body)
		}
	})
}
