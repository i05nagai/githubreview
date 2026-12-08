package githubx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

	pr, err := c.GetPR(context.Background(), "owner", "repo", 42)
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
		if r.URL.Query().Get("page") == "2" {
			json.NewEncoder(w).Encode(page2)
		} else {
			json.NewEncoder(w).Encode(page1)
		}
	})

	c, srv := newTestClient(mux)
	defer srv.Close()

	files, err := c.GetPRFiles(context.Background(), "owner", "repo", 1)
	if err != nil {
		t.Fatalf("GetPRFiles() error = %v", err)
	}
	if len(files) != 101 {
		t.Errorf("GetPRFiles() returned %d files, want 101", len(files))
	}
	if files[0].Filename != "file0.go" {
		t.Errorf("files[0].Filename = %q, want file0.go", files[0].Filename)
	}
	if files[100].Filename != "last.go" {
		t.Errorf("files[100].Filename = %q, want last.go", files[100].Filename)
	}
}

func TestGetPRFiles_exactlyOnePage(t *testing.T) {
	// Exactly 100 files: loop must fetch a second (empty) page before stopping.
	page1 := make([]PRFile, 100)
	for i := range page1 {
		page1[i] = PRFile{Filename: fmt.Sprintf("file%d.go", i)}
	}
	requests := 0

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/pulls/2/files", func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "1" {
			json.NewEncoder(w).Encode(page1)
		} else {
			json.NewEncoder(w).Encode([]PRFile{})
		}
	})

	c, srv := newTestClient(mux)
	defer srv.Close()

	files, err := c.GetPRFiles(context.Background(), "owner", "repo", 2)
	if err != nil {
		t.Fatalf("GetPRFiles() error = %v", err)
	}
	if len(files) != 100 {
		t.Errorf("GetPRFiles() returned %d files, want 100", len(files))
	}
	if requests != 2 {
		t.Errorf("expected 2 HTTP requests (page 1 + empty page 2), got %d", requests)
	}
}

func TestGetPR_nonOKStatus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/pulls/1", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
	})

	c, srv := newTestClient(mux)
	defer srv.Close()

	_, err := c.GetPR(context.Background(), "owner", "repo", 1)
	if err == nil {
		t.Fatal("GetPR() expected error for 404, got nil")
	}
	if !strings.Contains(err.Error(), "404") {
		t.Errorf("GetPR() error = %v, want it to contain 404", err)
	}
}

func TestCreateReview(t *testing.T) {
	var gotReq CreateReviewRequest

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/pulls/5/reviews", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&gotReq); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":999,"html_url":"https://github.com/owner/repo/pull/5#pullrequestreview-999"}`)
	})

	c, srv := newTestClient(mux)
	defer srv.Close()

	req := &CreateReviewRequest{
		CommitID: "abc",
		Event:    "COMMENT",
		Comments: []ReviewComment{{Path: "main.go", Line: 1, Side: "RIGHT", Body: "test"}},
	}
	resp, err := c.CreateReview(context.Background(), "owner", "repo", 5, req)
	if err != nil {
		t.Fatalf("CreateReview() error = %v", err)
	}
	if resp.ID != 999 {
		t.Errorf("CreateReview() ID = %d, want 999", resp.ID)
	}

	// Verify the request body was serialised correctly.
	if gotReq.CommitID != "abc" {
		t.Errorf("request CommitID = %q, want abc", gotReq.CommitID)
	}
	if gotReq.Event != "COMMENT" {
		t.Errorf("request Event = %q, want COMMENT", gotReq.Event)
	}
	if len(gotReq.Comments) != 1 || gotReq.Comments[0].Path != "main.go" {
		t.Errorf("request Comments = %+v, want [{main.go 1 RIGHT test}]", gotReq.Comments)
	}
}

func TestCreateReview_nonOKStatus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/pulls/5/reviews", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"Unprocessable Entity"}`, http.StatusUnprocessableEntity)
	})

	c, srv := newTestClient(mux)
	defer srv.Close()

	req := &CreateReviewRequest{Event: "COMMENT", Comments: []ReviewComment{}}
	_, err := c.CreateReview(context.Background(), "owner", "repo", 5, req)
	if err == nil {
		t.Fatal("CreateReview() expected error for 422, got nil")
	}
	if !strings.Contains(err.Error(), "422") {
		t.Errorf("CreateReview() error = %v, want it to contain 422", err)
	}
}
