package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListRepos_FetchesAllPages(t *testing.T) {
	page := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page++
		if r.URL.Path == "/user/repos" {
			var repos []map[string]interface{}
			if page == 1 {
				repos = []map[string]interface{}{
					{"full_name": "owner/repo1", "clone_url": "https://github.com/owner/repo1.git"},
				}
				w.Header().Set("Link", `<`+r.URL.Host+`/user/repos?page=2>; rel="next"`)
			} else {
				repos = []map[string]interface{}{
					{"full_name": "owner/repo2", "clone_url": "https://github.com/owner/repo2.git"},
				}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(repos)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	repos, err := listRepos(server.URL, "fake-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repos) != 2 {
		t.Fatalf("got %d repos, want 2", len(repos))
	}
	if repos[0].FullName != "owner/repo1" {
		t.Errorf("got %q, want owner/repo1", repos[0].FullName)
	}
	if repos[1].FullName != "owner/repo2" {
		t.Errorf("got %q, want owner/repo2", repos[1].FullName)
	}
}

func TestListRepos_ReturnsCloneURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		repos := []map[string]interface{}{
			{"full_name": "org/myrepo", "clone_url": "https://github.com/org/myrepo.git"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(repos)
	}))
	defer server.Close()

	repos, err := listRepos(server.URL, "fake-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repos[0].CloneURL != "https://github.com/org/myrepo.git" {
		t.Errorf("got clone URL %q, want https://github.com/org/myrepo.git", repos[0].CloneURL)
	}
}
