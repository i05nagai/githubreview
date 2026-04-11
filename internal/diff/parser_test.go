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
			name: "context lines only (no additions or deletions)",
			patch: `@@ -3,3 +3,3 @@
 line three
 line four
 line five`,
			want: map[int]bool{3: true, 4: true, 5: true},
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
				1:  true, // context
				2:  true, // "+new"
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
		{
			name: "pure deletion hunk followed by addition hunk",
			patch: `@@ -1,3 +1,0 @@
-del a
-del b
-del c
@@ -10,2 +7,3 @@
 ctx
+added
 ctx2`,
			want: map[int]bool{
				7: true, // context
				8: true, // "+added"
				9: true, // context2
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidLines(tt.patch)
			if len(got) != len(tt.want) {
				t.Errorf("ValidLines() returned %d lines, want %d\ngot:  %v\nwant: %v",
					len(got), len(tt.want), got, tt.want)
				return
			}
			for line := range tt.want {
				if !got[line] {
					t.Errorf("line %d expected to be valid but was not; got: %v", line, got)
				}
			}
			for line := range got {
				if !tt.want[line] {
					t.Errorf("line %d not expected to be valid; got: %v", line, got)
				}
			}
		})
	}
}

func TestParseHunkStart(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   int
	}{
		{"standard with counts", "@@ -0,0 +1,3 @@", 1},
		{"start at line 10", "@@ -10,6 +10,7 @@", 10},
		{"start at line 25 zero count", "@@ -1,2 +25,0 @@", 25},
		{"no count suffix", "@@ -3,7 +3 @@ func foo() {", 3},
		{"single line new file", "@@ -0,0 +1 @@", 1},
		{"no plus sign falls back to 1", "@@ -1,2 @@", 1},
		{"plus zero treated as invalid falls back to 1", "@@ -1,2 +0,0 @@", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseHunkStart(tt.header)
			if got != tt.want {
				t.Errorf("parseHunkStart(%q) = %d, want %d", tt.header, got, tt.want)
			}
		})
	}
}
