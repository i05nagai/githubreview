package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(mux *http.ServeMux) (*Client, *httptest.Server) {
	srv := httptest.NewServer(mux)
	c := NewClient("test-token").WithBaseURL(srv.URL)
	return c, srv
}

func TestGetPR(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/pulls/42", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"number":42,"head":{"sha":"abc123"}}`)
	})

	c, srv := newTestClient(mux)
	defer srv.Close()

	pr, err := c.GetPR("owner", "repo", 42)
	if err != nil {
		t.Fatalf("GetPR() error = %v", err)
	}
	if pr.Number != 42 || pr.Head.SHA != "abc123" {
		t.Errorf("GetPR() = %+v, want number=42 sha=abc123", pr)
	}
}

func TestGetPRFiles_pagination(t *testing.T) {
	// First page returns 100 files (triggers next page fetch).
	// Second page returns 1 file (signals end of pagination).
	page1 := make([]PRFile, 100)
	for i := range page1 {
		page1[i] = PRFile{Filename: fmt.Sprintf("file%d.go", i)}
	}
	page2 := []PRFile{{Filename: "last.go"}}

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/pulls/1/files", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Query().Get("page")
		if p == "2" {
			json.NewEncoder(w).Encode(page2)
		} else {
			json.NewEncoder(w).Encode(page1)
		}
	})

	c, srv := newTestClient(mux)
	defer srv.Close()

	files, err := c.GetPRFiles("owner", "repo", 1)
	if err != nil {
		t.Fatalf("GetPRFiles() error = %v", err)
	}
	if len(files) != 101 {
		t.Errorf("GetPRFiles() returned %d files, want 101", len(files))
	}
}

func TestGetPR_nonOKStatus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/pulls/1", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
	})

	c, srv := newTestClient(mux)
	defer srv.Close()

	_, err := c.GetPR("owner", "repo", 1)
	if err == nil {
		t.Error("GetPR() expected error for 404, got nil")
	}
}

func TestCreateReview(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/pulls/5/reviews", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req CreateReviewRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":999,"html_url":"https://github.com/owner/repo/pull/5#pullrequestreview-999"}`)
	})

	c, srv := newTestClient(mux)
	defer srv.Close()

	req := &CreateReviewRequest{
		CommitID: "abc",
		Event:    "COMMENT",
		Comments: []ReviewComment{{Path: "main.go", Line: 1, Side: "RIGHT", Body: "test"}},
	}
	resp, err := c.CreateReview("owner", "repo", 5, req)
	if err != nil {
		t.Fatalf("CreateReview() error = %v", err)
	}
	if resp.ID != 999 {
		t.Errorf("CreateReview() ID = %d, want 999", resp.ID)
	}
}
