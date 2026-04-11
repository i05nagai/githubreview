package diff

import (
	"testing"
)

func TestValidLines(t *testing.T) {
	tests := []struct {
		name  string
		patch string
		want  map[int]bool
	}{
		{
			name:  "empty patch (binary file)",
			patch: "",
			want:  map[int]bool{},
		},
		{
			name: "new file",
			patch: `@@ -0,0 +1,3 @@
+line one
+line two
+line three`,
			want: map[int]bool{1: true, 2: true, 3: true},
		},
		{
			name: "modification with context",
			patch: `@@ -10,6 +10,7 @@
 context before
-old line
+new line a
+new line b
 context after`,
			want: map[int]bool{
				10: true, // context "context before"
				11: true, // "+new line a"
				12: true, // "+new line b"
				13: true, // context "context after"
			},
		},
		{
			name: "deletion only",
			patch: `@@ -5,3 +5,0 @@
-deleted a
-deleted b
-deleted c`,
			want: map[int]bool{},
		},
		{
			name: "multiple hunks",
			patch: `@@ -1,2 +1,2 @@
 unchanged
-old
+new
@@ -20,3 +20,4 @@
 ctx1
+extra
 ctx2
 ctx3`,
			want: map[int]bool{
				1: true,  // context
				2: true,  // "+new"
				20: true, // "ctx1"
				21: true, // "+extra"
				22: true, // "ctx2"
				23: true, // "ctx3"
			},
		},
		{
			name: "no newline at end of file marker is skipped",
			patch: `@@ -0,0 +1,2 @@
+line one
+line two
\ No newline at end of file`,
			want: map[int]bool{1: true, 2: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidLines(tt.patch)
			if len(got) != len(tt.want) {
				t.Errorf("ValidLines() returned %d lines, want %d\ngot: %v\nwant: %v",
					len(got), len(tt.want), got, tt.want)
				return
			}
			for line := range tt.want {
				if !got[line] {
					t.Errorf("line %d expected to be valid but was not\ngot: %v", line, got)
				}
			}
			for line := range got {
				if !tt.want[line] {
					t.Errorf("line %d not expected to be valid\ngot: %v", line, got)
				}
			}
		})
	}
}

func TestParseHunkStart(t *testing.T) {
	tests := []struct {
		header string
		want   int
	}{
		{"@@ -0,0 +1,3 @@", 1},
		{"@@ -10,6 +10,7 @@", 10},
		{"@@ -1,2 +25,0 @@", 25},
		{"@@ -3,7 +3 @@ func foo() {", 3},
		{"@@ -0,0 +1 @@", 1},
	}

	for _, tt := range tests {
		got := parseHunkStart(tt.header)
		if got != tt.want {
			t.Errorf("parseHunkStart(%q) = %d, want %d", tt.header, got, tt.want)
		}
	}
}
