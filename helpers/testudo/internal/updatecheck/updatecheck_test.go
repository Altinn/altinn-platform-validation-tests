package updatecheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

const releaseCommit = "1a2b3c4d5e6f708192a3b4c5d6e7f80912a3b4c5"

// github answers the commits request for testudo-latest, or with status when
// it is not 200, and counts the requests.
func github(t *testing.T, status int) (*httptest.Server, *int) {
	t.Helper()
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if want := "/repos/Altinn/altinn-platform-validation-tests/commits/testudo-latest"; r.URL.Path != want {
			t.Errorf("path = %s, want %s", r.URL.Path, want)
		}
		if ua := r.Header.Get("User-Agent"); ua != "testudo" {
			t.Errorf("User-Agent = %q, want testudo", ua)
		}
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"sha":"` + releaseCommit + `","commit":{"committer":{"date":"2026-12-07T09:15:00+01:00"}},"files":[]}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &requests
}

func TestLatest(t *testing.T) {
	srv, requests := github(t, http.StatusOK)
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	c := Checker{
		Tag:        "testudo-latest",
		CacheFile:  filepath.Join(t.TempDir(), "testudo", "update-check-testudo-latest.json"),
		APIBaseURL: srv.URL,
		Now:        func() time.Time { return now },
	}

	want := Release{Commit: releaseCommit, CommitTime: time.Date(2026, 12, 7, 8, 15, 0, 0, time.UTC)}
	got, ok := c.Latest(context.Background())
	if !ok || got != want {
		t.Fatalf("Latest() = %+v, %v, want %+v, true", got, ok, want)
	}
	if *requests != 1 {
		t.Fatalf("requests = %d, want 1", *requests)
	}

	// Within MaxAge the answer comes from the cache file.
	now = now.Add(MaxAge - time.Minute)
	got, ok = c.Latest(context.Background())
	if !ok || got != want {
		t.Fatalf("Latest() from the cache = %+v, %v, want %+v, true", got, ok, want)
	}
	if *requests != 1 {
		t.Fatalf("requests = %d after a cached answer, want 1", *requests)
	}

	// After MaxAge GitHub is asked again.
	now = now.Add(2 * time.Minute)
	if _, ok := c.Latest(context.Background()); !ok {
		t.Fatal("Latest() after MaxAge failed")
	}
	if *requests != 2 {
		t.Fatalf("requests = %d after MaxAge, want 2", *requests)
	}
}

func TestLatestRemembersAFailure(t *testing.T) {
	srv, requests := github(t, http.StatusForbidden)
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	c := Checker{
		Tag:        "testudo-latest",
		CacheFile:  filepath.Join(t.TempDir(), "update-check-testudo-latest.json"),
		APIBaseURL: srv.URL,
		Now:        func() time.Time { return now },
	}

	for range 2 {
		if got, ok := c.Latest(context.Background()); ok {
			t.Fatalf("Latest() = %+v, true, want false when GitHub fails", got)
		}
	}
	if *requests != 1 {
		t.Fatalf("requests = %d, want 1: a failure is remembered for MaxAge", *requests)
	}
}

func TestLatestIgnoresTheCacheForAnotherTag(t *testing.T) {
	srv, requests := github(t, http.StatusOK)
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	file := filepath.Join(t.TempDir(), "update-check.json")
	other := Checker{Tag: "testudo-slim-latest", CacheFile: file, Now: func() time.Time { return now }}
	other.writeCache(cacheEntry{Tag: other.Tag, CheckedAt: now, Release: Release{Commit: "ffffffff"}})

	c := Checker{Tag: "testudo-latest", CacheFile: file, APIBaseURL: srv.URL, Now: func() time.Time { return now }}
	got, ok := c.Latest(context.Background())
	if !ok || got.Commit != releaseCommit {
		t.Fatalf("Latest() = %+v, %v, want %s from GitHub", got, ok, releaseCommit)
	}
	if *requests != 1 {
		t.Fatalf("requests = %d, want 1", *requests)
	}
}

func TestLatestWithoutCache(t *testing.T) {
	srv, requests := github(t, http.StatusOK)
	c := Checker{Tag: "testudo-latest", APIBaseURL: srv.URL}
	for range 2 {
		if _, ok := c.Latest(context.Background()); !ok {
			t.Fatal("Latest() failed")
		}
	}
	if *requests != 2 {
		t.Fatalf("requests = %d, want 2 without a cache file", *requests)
	}
}
