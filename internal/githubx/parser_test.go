package githubx

import (
	"testing"
)

func TestParsePRURL(t *testing.T) {
	tests := []struct {
		name    string
		rawURL  string
		owner   string
		repo    string
		number  int
		wantErr bool
	}{
		{
			name:   "valid canonical URL",
			rawURL: "https://github.com/owner/repo/pull/42",
			owner:  "owner", repo: "repo", number: 42,
		},
		{
			name:   "URL with trailing path segment",
			rawURL: "https://github.com/owner/repo/pull/42/files",
			owner:  "owner", repo: "repo", number: 42,
		},
		{
			name:   "URL with fragment",
			rawURL: "https://github.com/owner/repo/pull/42#issuecomment-123",
			owner:  "owner", repo: "repo", number: 42,
		},
		{
			name:    "non-github host",
			rawURL:  "https://gitlab.com/owner/repo/pull/1",
			wantErr: true,
		},
		{
			name:    "github.com subdomain rejected",
			rawURL:  "https://api.github.com/owner/repo/pull/1",
			wantErr: true,
		},
		{
			name:    "issues URL instead of pull",
			rawURL:  "https://github.com/owner/repo/issues/42",
			wantErr: true,
		},
		{
			name:    "PR number is not an integer",
			rawURL:  "https://github.com/owner/repo/pull/abc",
			wantErr: true,
		},
		{
			name:    "empty string",
			rawURL:  "",
			wantErr: true,
		},
		{
			name:    "no path",
			rawURL:  "https://github.com",
			wantErr: true,
		},
		{
			name:    "invalid URL",
			rawURL:  "://bad",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, repo, number, err := parsePRURL(tt.rawURL)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parsePRURL(%q) error = %v, wantErr %v", tt.rawURL, err, tt.wantErr)
			}
			if !tt.wantErr {
				if owner != tt.owner || repo != tt.repo || number != tt.number {
					t.Errorf("parsePRURL(%q) = (%q, %q, %d), want (%q, %q, %d)",
						tt.rawURL, owner, repo, number, tt.owner, tt.repo, tt.number)
				}
			}
		})
	}
}
