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
		// Exact path match, line in diff → inline comment.
		{File: "src/main.go", Line: 1, Severity: "error", Message: "bad package", Source: "pkg.Check"},
		// Absolute path with strip prefix → matches after stripping.
		{File: "/home/ci/repo/src/util.go", Line: 11, Severity: "warning", Message: "line too long", Source: "line.Check"},
		// Line not in diff → skipped.
		{File: "src/main.go", Line: 99, Severity: "error", Message: "not in diff"},
		// File not in PR → skipped.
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
		t.Errorf("comment[0] = %+v, want path=src/main.go line=1 side=RIGHT", c0)
	}
	if !strings.Contains(c0.Body, "bad package") {
		t.Errorf("comment[0] body missing message: %s", c0.Body)
	}

	c1 := result.Comments[1]
	if c1.Path != "src/util.go" || c1.Line != 11 {
		t.Errorf("comment[1] = %+v, want path=src/util.go line=11", c1)
	}

	// Verify skipped identity (not just count).
	s0 := result.Skipped[0]
	if s0.File != "src/main.go" || s0.Line != 99 {
		t.Errorf("skipped[0] = %+v, want file=src/main.go line=99", s0)
	}
	s1 := result.Skipped[1]
	if s1.File != "src/other.go" || s1.Line != 1 {
		t.Errorf("skipped[1] = %+v, want file=src/other.go line=1", s1)
	}
}

func TestMatch_suffixFallback(t *testing.T) {
	// Verify the suffix-match path fires when exact match fails.
	prFiles := []github.PRFile{{
		Filename: "src/main.go",
		Patch:    "@@ -0,0 +1 @@\n+package main",
	}}
	violations := []checkstyle.Violation{
		// Path has a residual prefix that strip-prefix didn't remove.
		{File: "extra/prefix/src/main.go", Line: 1, Severity: "error", Message: "oops"},
	}
	result := Match(Config{Violations: violations, PRFiles: prFiles})
	if len(result.Comments) != 1 {
		t.Errorf("expected suffix match to produce 1 comment, got %d", len(result.Comments))
	}
}

func TestMatch_falseSuffixRejected(t *testing.T) {
	// "evil-src/main.go" must NOT match "src/main.go" via suffix.
	prFiles := []github.PRFile{{
		Filename: "src/main.go",
		Patch:    "@@ -0,0 +1 @@\n+x",
	}}
	violations := []checkstyle.Violation{
		{File: "evil-src/main.go", Line: 1, Severity: "error", Message: "should not match"},
	}
	result := Match(Config{Violations: violations, PRFiles: prFiles})
	if len(result.Comments) != 0 {
		t.Errorf("expected no comments for false suffix match, got %d", len(result.Comments))
	}
	if len(result.Skipped) != 1 {
		t.Errorf("expected 1 skipped for false suffix match, got %d", len(result.Skipped))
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
		// Prefix does not match → no-op strip, still trim leading slash.
		{"/other/path/src/main.go", "/home/ci/repo/", "other/path/src/main.go"},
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

	t.Run("pipe in file path is escaped", func(t *testing.T) {
		skipped := []checkstyle.Violation{
			{File: "src/a|b.go", Line: 1, Severity: "error", Message: "msg|with|pipes"},
		}
		body := BuildSkippedBody(skipped)
		if strings.Contains(body, "a|b.go") {
			t.Errorf("unescaped pipe in file path would break table: %s", body)
		}
		if !strings.Contains(body, `a\|b.go`) {
			t.Errorf("expected escaped pipe in file path, got: %s", body)
		}
	})
}

func TestFormatComment(t *testing.T) {
	tests := []struct {
		name     string
		v        checkstyle.Violation
		contains []string
		absent   []string
	}{
		{
			name:     "error with source and column",
			v:        checkstyle.Violation{Severity: "error", Message: "bad thing", Source: "com.check.Bad", Column: 5},
			contains: []string{":red_circle:", "**error**", "bad thing", "com.check.Bad", "5"},
		},
		{
			name:     "warning without source or column",
			v:        checkstyle.Violation{Severity: "warning", Message: "watch out"},
			contains: []string{":yellow_circle:", "**warning**", "watch out"},
			absent:   []string{"Source", "Column"},
		},
		{
			name:     "info severity",
			v:        checkstyle.Violation{Severity: "info", Message: "fyi"},
			contains: []string{":blue_circle:"},
		},
		{
			name:     "unknown severity uses default icon",
			v:        checkstyle.Violation{Severity: "critical", Message: "bad"},
			contains: []string{":white_circle:", "critical"},
		},
		{
			name:     "markdown in message is escaped",
			v:        checkstyle.Violation{Severity: "error", Message: "a|b\nc"},
			contains: []string{`a\|b`, "c"},
			absent:   []string{"a|b"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatComment(tt.v)
			for _, want := range tt.contains {
				if !strings.Contains(got, want) {
					t.Errorf("formatComment() = %q, want it to contain %q", got, want)
				}
			}
			for _, unwanted := range tt.absent {
				if strings.Contains(got, unwanted) {
					t.Errorf("formatComment() = %q, should not contain %q", got, unwanted)
				}
			}
		})
	}
}

func TestEscapeMarkdown(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"foo|bar", `foo\|bar`},
		{"line1\nline2", "line1 line2"},
		{"foo|bar\nbaz", `foo\|bar baz`},
		{"no special chars", "no special chars"},
		{"back`tick", "back'tick"},
	}
	for _, tt := range tests {
		got := escapeMarkdown(tt.input)
		if got != tt.want {
			t.Errorf("escapeMarkdown(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
