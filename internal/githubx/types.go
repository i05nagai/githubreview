package githubx

// PR represents the fields we need from GET /repos/{owner}/{repo}/pulls/{number}.
type PR struct {
	Number int `json:"number"`
	Head   struct {
		SHA string `json:"sha"`
	} `json:"head"`
}

// PRFile is one entry from GET /repos/{owner}/{repo}/pulls/{number}/files.
type PRFile struct {
	Filename string `json:"filename"`
	Status   string `json:"status"` // "added", "modified", "removed", "renamed"
	Patch    string `json:"patch"`  // unified diff; absent for binary files
}

// ReviewComment is a single inline comment in a CreateReviewRequest.
type ReviewComment struct {
	Path string `json:"path"`
	Line int    `json:"line"` // new-file line number (must be in a diff hunk)
	Side string `json:"side"` // always "RIGHT" for new-file lines
	Body string `json:"body"`
}

// CreateReviewRequest is the body for POST .../pulls/{number}/reviews.
type CreateReviewRequest struct {
	CommitID string          `json:"commit_id"`
	Body     string          `json:"body,omitempty"`
	Event    string          `json:"event"` // "COMMENT"
	Comments []ReviewComment `json:"comments"`
}

// CreateReviewResponse is the minimal response we care about.
type CreateReviewResponse struct {
	ID      int64  `json:"id"`
	HTMLURL string `json:"html_url"`
}
